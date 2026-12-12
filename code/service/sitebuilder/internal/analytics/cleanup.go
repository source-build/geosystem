package analytics

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/siteanalytics"
)

type Cleanup struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func StartCleanup(db *gorm.DB) *Cleanup {
	ctx, cancel := context.WithCancel(context.Background())
	worker := &Cleanup{cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(worker.done)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			if ctx.Err() != nil {
				return
			}
			if err := cleanupExpired(ctx, db); err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("[sitebuilder analytics]: cleanup failed: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return worker
}

func (w *Cleanup) Stop() {
	w.cancel()
	<-w.done
}

func cleanupExpired(parent context.Context, db *gorm.DB) error {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	now := time.Now()
	zone := time.FixedZone("Asia/Shanghai", 8*60*60)
	localNow := now.In(zone)
	eventCutoff := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, zone).AddDate(0, 0, -89)
	dateCutoff := eventCutoff.Format(time.DateOnly)
	targets := []struct {
		table  string
		column string
		cutoff any
	}{
		{strconv.Quote(siteanalytics.SiteVisitEvent{}.TableName()), "created_at", eventCutoff},
		{strconv.Quote(siteanalytics.SiteVisitDailyVisitor{}.TableName()), "date", dateCutoff},
		{strconv.Quote(siteanalytics.SiteVisitDaily{}.TableName()), "date", dateCutoff},
		{strconv.Quote(siteanalytics.SiteRequestDaily{}.TableName()), "date", dateCutoff},
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locks []map[string]any
		if err := fit.HandleGormQueryError(tx.Raw("SELECT pg_try_advisory_xact_lock(?) AS acquired", int64(73020261020)).Find(&locks).Error); err != nil {
			return err
		}
		if len(locks) == 0 || locks[0]["acquired"] != true {
			return nil
		}
		for _, target := range targets {
			for batch := 0; batch < 10; batch++ {
				if err := ctx.Err(); err != nil {
					return err
				}
				query := tx.Exec("DELETE FROM "+target.table+" WHERE id IN (SELECT id FROM "+target.table+" WHERE "+target.column+" < ? ORDER BY id LIMIT 1000)", target.cutoff)
				if err := fit.HandleGormQueryError(query.Error); err != nil {
					return err
				}
				if query.RowsAffected < 1000 {
					break
				}
			}
		}
		return nil
	})
}
