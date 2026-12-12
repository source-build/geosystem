package siteanalytics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const MaxDimensionValues = 100

type Visit struct {
	Owner
	EventID   string
	VisitorID string
	ClientIP  string
	Path      string
	Host      string
	Referrer  string
	Source    string
	Medium    string
	Campaign  string
	Device    string
}

type Request struct {
	Owner
	Path       string
	Host       string
	Status     int
	DurationMS int64
	OccurredAt time.Time
}

func RecordVisit(ctx context.Context, db *gorm.DB, value Visit) error {
	if err := validOwner(value.Owner); err != nil {
		return err
	}
	if value.EventID == "" || len(value.EventID) > 64 || cleanValue(value.EventID, 64) != value.EventID {
		return fmt.Errorf("访问事件标识无效")
	}
	if value.Path == "" || !strings.HasPrefix(value.Path, "/") || len(value.Path) > 512 || len(value.Host) > 128 || value.Host == "" {
		return fmt.Errorf("访问页面或域名无效")
	}
	if len(value.VisitorID) > 64 {
		return fmt.Errorf("访客标识无效")
	}
	now := time.Now()
	date := Day(now)
	visitorHash := ""
	if value.VisitorID != "" {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", value.ProjectID, value.VisitorID)))
		visitorHash = hex.EncodeToString(sum[:])
	}
	var clientIP *string
	if addr, err := netip.ParseAddr(strings.TrimSpace(value.ClientIP)); err == nil && addr.Zone() == "" {
		normalized := addr.Unmap().String()
		clientIP = &normalized
	}
	dimensions := []struct{ name, value string }{
		{"total", ""}, {"page", value.Path}, {"host", strings.ToLower(value.Host)},
		{"referrer", referrerValue(value.Referrer, value.Host)},
		{"source", cleanValue(value.Source, 128)}, {"medium", cleanValue(value.Medium, 128)}, {"campaign", cleanValue(value.Campaign, 128)},
		{"device", normalizeDevice(value.Device)},
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		lock := fmt.Sprintf("site_visit:%d:%s", value.ProjectID, date)
		if err := fit.HandleGormQueryError(tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", lock).Error); err != nil {
			return err
		}
		event := SiteVisitEvent{TenantID: value.TenantID, CreatorUserID: value.CreatorUserID, ProjectID: value.ProjectID, EventID: value.EventID, ClientIP: clientIP, VisitorHash: visitorHash, Path: value.Path, Host: strings.ToLower(value.Host), CreatedAt: now}
		insert := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "project_id"}, {Name: "event_id"}}, DoNothing: true}).Create(&event)
		if err := fit.HandleGormQueryError(insert.Error); err != nil {
			return err
		}
		if insert.RowsAffected == 0 {
			return nil
		}
		for _, dimension := range dimensions {
			fieldValue := dimension.value
			if dimension.name == "referrer" || dimension.name == "source" || dimension.name == "medium" || dimension.name == "campaign" {
				var err error
				fieldValue, err = boundedDimension(tx, value.Owner, date, dimension.name, fieldValue)
				if err != nil {
					return err
				}
			}
			daily := SiteVisitDaily{TenantID: value.TenantID, CreatorUserID: value.CreatorUserID, ProjectID: value.ProjectID, Date: date, Dimension: dimension.name, Value: fieldValue, PV: 1}
			conflict := clause.OnConflict{
				Columns:   []clause.Column{{Name: "project_id"}, {Name: "date"}, {Name: "dimension"}, {Name: "value"}},
				DoUpdates: clause.Assignments(map[string]any{"pv": gorm.Expr(strconv.Quote(SiteVisitDaily{}.TableName()) + ".pv + EXCLUDED.pv")}),
			}
			if err := fit.HandleGormQueryError(tx.Clauses(conflict).Create(&daily).Error); err != nil {
				return err
			}
			if visitorHash == "" {
				continue
			}
			visitor := SiteVisitDailyVisitor{TenantID: value.TenantID, CreatorUserID: value.CreatorUserID, ProjectID: value.ProjectID, Date: date, Dimension: dimension.name, Value: fieldValue, VisitorHash: visitorHash}
			if err := fit.HandleGormQueryError(tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "project_id"}, {Name: "date"}, {Name: "dimension"}, {Name: "value"}, {Name: "visitor_hash"}}, DoNothing: true}).Create(&visitor).Error); err != nil {
				return err
			}
		}
		return nil
	})
}

func boundedDimension(tx *gorm.DB, owner Owner, date, dimension, value string) (string, error) {
	var exists int64
	query := tx.Model(&SiteVisitDaily{}).Where("project_id = ? AND tenant_id = ? AND creator_user_id = ? AND date = ? AND dimension = ?", owner.ProjectID, owner.TenantID, owner.CreatorUserID, date, dimension)
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).Where("value = ?", value).Count(&exists).Error); err != nil {
		return "", err
	}
	if exists > 0 {
		return value, nil
	}
	var count int64
	if err := fit.HandleGormQueryError(query.Count(&count).Error); err != nil {
		return "", err
	}
	if count >= MaxDimensionValues {
		return "other", nil
	}
	return value, nil
}

func validOwner(owner Owner) error {
	if owner.ProjectID == 0 || owner.CreatorUserID == 0 || owner.TenantID == "" || len(owner.TenantID) > 6 {
		return fmt.Errorf("站点统计归属无效")
	}
	return nil
}

func normalizeDevice(value string) string {
	switch value {
	case "desktop", "mobile", "tablet":
		return value
	default:
		return "unknown"
	}
}

func RecordRequests(ctx context.Context, db *gorm.DB, values []Request) error {
	if len(values) == 0 {
		return nil
	}
	now := time.Now()
	rows := map[string]*SiteRequestDaily{}
	for _, value := range values {
		if err := validOwner(value.Owner); err != nil {
			return err
		}
		if value.Status < 200 || (value.Status >= 300 && value.Status < 400) {
			continue
		}
		if value.Path == "" || len(value.Path) > 512 || value.Host == "" || len(value.Host) > 128 {
			return fmt.Errorf("页面请求维度无效")
		}
		at := value.OccurredAt
		if at.IsZero() {
			at = now
		}
		date := Day(at)
		key := fmt.Sprintf("%d\x00%s\x00%s\x00%s", value.ProjectID, date, value.Path, value.Host)
		row := rows[key]
		if row == nil {
			row = &SiteRequestDaily{TenantID: value.TenantID, CreatorUserID: value.CreatorUserID, ProjectID: value.ProjectID, Date: date, Path: value.Path, Host: value.Host}
			rows[key] = row
		}
		duration := value.DurationMS
		if duration < 0 {
			duration = 0
		}
		row.Requests++
		if value.Status == 404 {
			row.NotFound++
		}
		if value.Status >= 500 {
			row.ServerErrors++
		}
		row.DurationMS += duration
		if duration > row.MaxDurationMS {
			row.MaxDurationMS = duration
		}
	}
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		table := strconv.Quote(SiteRequestDaily{}.TableName())
		conflict := clause.OnConflict{
			Columns: []clause.Column{{Name: "project_id"}, {Name: "date"}, {Name: "path"}, {Name: "host"}},
			DoUpdates: clause.Assignments(map[string]any{
				"requests":        gorm.Expr(table + ".requests + EXCLUDED.requests"),
				"not_found":       gorm.Expr(table + ".not_found + EXCLUDED.not_found"),
				"server_errors":   gorm.Expr(table + ".server_errors + EXCLUDED.server_errors"),
				"duration_ms":     gorm.Expr(table + ".duration_ms + EXCLUDED.duration_ms"),
				"max_duration_ms": gorm.Expr("GREATEST(" + table + ".max_duration_ms, EXCLUDED.max_duration_ms)"),
			}),
		}
		for _, key := range keys {
			if err := fit.HandleGormQueryError(tx.Clauses(conflict).Create(rows[key]).Error); err != nil {
				return err
			}
		}
		return nil
	})
}
