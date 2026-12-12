package consumer

import (
	"context"
	"fmt"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/producer"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func reconcileAbandonedTurns(ctx context.Context) error {
	now := time.Now()
	queuedCutoff := now.Add(-2 * time.Minute)
	runningCutoff := now.Add(-35 * time.Minute)
	var turns []models.SiteRefinementTurn
	if err := fit.HandleGormQueryError(fit.PG.WithContext(ctx).
		Where("(status = ? AND updated_at < ?) OR (status = ? AND updated_at < ?)", "queued", queuedCutoff, "running", runningCutoff).
		Order("id").Limit(50).Find(&turns).Error); err != nil {
		return err
	}
	var lastErr error
	for _, turn := range turns {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if turn.Status == "queued" {
			var session models.SiteRefinementSession
			if err := fit.HandleGormQueryError(fit.PG.WithContext(ctx).Select("id, tenant_id, creator_user_id, status").Where("id = ?", turn.SessionID).Take(&session).Error); err != nil {
				lastErr = err
				continue
			}
			if session.ID == 0 || session.Status != "running" {
				continue
			}
			queue, err := producer.NewRefinementTurnQueue()
			if err == nil {
				err = queue.Publish(types.RefinementTurnMessage{SessionID: session.ID, TurnID: turn.ID, TenantID: session.TenantID, UserID: session.CreatorUserID})
				queue.Close()
			}
			if err != nil {
				lastErr = fmt.Errorf("重投优化轮次 %d: %w", turn.ID, err)
				continue
			}
			if err := fit.HandleGormQueryError(fit.PG.WithContext(ctx).Model(&models.SiteRefinementTurn{}).
				Where("id = ? AND status = ?", turn.ID, "queued").Update("updated_at", now).Error); err != nil {
				lastErr = err
			}
			continue
		}
		if err := failAbandonedTurn(ctx, turn.ID, runningCutoff); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func failAbandonedTurn(ctx context.Context, turnID uint, cutoff time.Time) error {
	return fit.PG.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var turn models.SiteRefinementTurn
		result, err := fit.HandleGormQueryErrorFromTx(tx.Where("id = ?", turnID).Take(&turn))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 || turn.Status != "running" || !turn.UpdatedAt.Before(cutoff) {
			return nil
		}
		var session models.SiteRefinementSession
		result, err = fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", turn.SessionID).Take(&session))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 || session.Status != "running" {
			return nil
		}
		result, err = fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ? AND updated_at < ?", turn.ID, "running", cutoff).Take(&turn))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 {
			return nil
		}
		var unsettled int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("turn_id = ? AND billing_status <> ?", turn.ID, "settled").Count(&unsettled).Error); err != nil {
			return err
		}
		status := "active"
		if unsettled > 0 {
			status = "billing_pending"
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementTurn{}).Where("id = ? AND status = ?", turn.ID, "running").Updates(map[string]any{"status": "failed", "error_message": "任务中断，请检查账务与候选页面"}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", session.ID, "running").Updates(map[string]any{"status": status, "error_message": "优化任务中断"}).Error)
	})
}
