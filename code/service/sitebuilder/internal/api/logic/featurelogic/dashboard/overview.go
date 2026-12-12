package dashboard

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/dashboardscope"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type OverviewLogic struct {
	PG         *gorm.DB
	Ctx        context.Context
	TenantId   string
	UserId     uint
	PlatformId string
}

// Overview 查询建站仪表盘
func (l *OverviewLogic) Overview(days int) (any, error) {
	scope, err := dashboardscope.Resolve(l.Ctx, l.TenantId, l.UserId, l.PlatformId)
	if err != nil {
		if errors.Is(err, dashboardscope.ErrIdentity) {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询仪表盘权限失败", err)
	}
	period, err := dashboardscope.NewPeriod(days)
	if err != nil {
		return fres.ClientErrResp(fres.StatusClientErr, err.Error())
	}
	query := scope.Apply(l.PG.Model(&models.SiteBuild{}), "creator_user_id").
		Where("created_at >= ? AND created_at < ?", period.Start, period.End)
	state := fmt.Sprintf("CASE WHEN status = '%s' THEN 'succeeded' WHEN status = '%s' THEN 'failed' WHEN status = '%s' THEN 'cancelled' ELSE 'running' END", bizstatus.SiteBuildCompleted, bizstatus.SiteBuildFailed, bizstatus.SiteBuildCancelled)
	_, offset := period.Start.Zone()
	day := fmt.Sprintf("TO_CHAR(created_at AT TIME ZONE INTERVAL '%d seconds', 'YYYY-MM-DD')", offset)
	var rows []map[string]any
	if err := fit.HandleGormQueryError(query.Session(&gorm.Session{}).
		Select(day + " AS date, " + state + " AS state, COUNT(*) AS value").
		Group(day).Group(state).Find(&rows).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询构建统计失败", err)
	}
	states := map[string]int64{"running": 0, "succeeded": 0, "failed": 0, "cancelled": 0}
	counts := make(map[string]int64, period.Days)
	var total int64
	for _, row := range rows {
		value, err := strconv.ParseInt(text(row["value"]), 10, 64)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "解析构建统计失败", err)
		}
		states[text(row["state"])] += value
		counts[text(row["date"])] += value
		total += value
	}
	trend := make([]fit.H, 0, len(period.Dates))
	for _, date := range period.Dates {
		trend = append(trend, fit.H{"date": date, "value": counts[date]})
	}
	projects := scope.Apply(l.PG.Model(&models.SiteProject{}), "creator_user_id")
	var projectCount, published int64
	if err := fit.HandleGormQueryError(projects.Session(&gorm.Session{}).Count(&projectCount).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询站点统计失败", err)
	}
	if err := fit.HandleGormQueryError(projects.Session(&gorm.Session{}).
		Where("published_revision_id IS NOT NULL AND published_revision_id > 0").Count(&published).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询上线站点统计失败", err)
	}
	recent := []map[string]any{}
	if err := fit.HandleGormQueryError(projects.Session(&gorm.Session{}).
		Where("created_at >= ? AND created_at < ?", period.Start, period.End).
		Select("id, name AS title, 'site' AS kind, CASE WHEN published_revision_id IS NOT NULL AND published_revision_id > 0 THEN 'published' ELSE 'unpublished' END AS dashboard_status, created_at").
		Order("created_at DESC, id DESC").Limit(6).Find(&recent).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询最近站点失败", err)
	}
	for _, item := range recent {
		item["status"] = text(item["dashboard_status"])
		delete(item, "dashboard_status")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{
		"dates":  period.Dates,
		"tasks":  []fit.H{{"key": "site_build", "label": "站点构建", "total": total, "states": states, "trend": trend}},
		"sites":  fit.H{"total": projectCount, "published": published, "unpublished": projectCount - published},
		"recent": recent,
	}}, nil
}

func text(value any) string {
	if bytes, ok := value.([]byte); ok {
		return string(bytes)
	}
	return fmt.Sprint(value)
}
