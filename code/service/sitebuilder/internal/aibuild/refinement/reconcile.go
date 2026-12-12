package refinement

import (
	"context"
	"fmt"
	"time"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func ReconcileAbandonedConfirmations(ctx context.Context, db *gorm.DB) error {
	var sessions []models.SiteRefinementSession
	cutoff := time.Now().Add(-10 * time.Minute)
	if err := fit.HandleGormQueryError(db.WithContext(ctx).Where("status IN ? AND updated_at < ?", []string{"confirming", "confirming_running", "cleanup_pending"}, cutoff).Order("id").Limit(50).Find(&sessions).Error); err != nil {
		return err
	}
	var lastErr error
	for _, snapshot := range sessions {
		if err := reconcileConfirmation(ctx, db, snapshot.ID, cutoff); err != nil {
			lastErr = fmt.Errorf("优化会话 %d 清理失败: %w", snapshot.ID, err)
		}
	}
	return lastErr
}

func reconcileConfirmation(ctx context.Context, db *gorm.DB, sessionID uint, cutoff time.Time) error {
	var session models.SiteRefinementSession
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status IN ? AND updated_at < ?", sessionID, []string{"confirming", "confirming_running", "cleanup_pending"}, cutoff).Take(&session))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 || session.ConfirmedBuildID == nil {
			session.ID = 0
			return nil
		}
		var count int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRevision{}).Where("build_id = ?", *session.ConfirmedBuildID).Count(&count).Error); err != nil {
			return err
		}
		if count > 0 {
			session.ID = 0
			return nil
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", session.ID).Updates(map[string]any{"status": "cleanup_pending", "error_message": "正在清理中断的确认构建"}).Error)
	})
	if err != nil || session.ID == 0 {
		return err
	}
	var pages []models.SiteRefinementPage
	if err := fit.HandleGormQueryError(db.WithContext(ctx).Where("session_id = ?", session.ID).Find(&pages).Error); err != nil {
		return err
	}
	var assets []models.SiteArtifact
	if err := fit.HandleGormQueryError(db.WithContext(ctx).Where("build_id = ? AND project_id = ? AND tenant_id = ? AND artifact_type = ?", session.BaseBuildID, session.ProjectID, session.TenantID, "asset").Find(&assets).Error); err != nil {
		return err
	}
	if err := CleanupStaleArtifacts(db, session, *session.ConfirmedBuildID, pages, assets); err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked models.SiteRefinementSession
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ?", session.ID, "cleanup_pending").Take(&locked).Error); err != nil {
			return err
		}
		if locked.ID == 0 {
			return nil
		}
		var project models.SiteProject
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("current_revision_id").Where("id = ? AND tenant_id = ? AND creator_user_id = ?", locked.ProjectID, locked.TenantID, locked.CreatorUserID).Take(&project).Error); err != nil {
			return err
		}
		status := "stale"
		if project.ID != 0 && project.CurrentRevisionID != nil && *project.CurrentRevisionID == locked.BaseRevisionID {
			status = "active"
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND status <> ?", *locked.ConfirmedBuildID, bizstatus.SiteBuildCompleted).Updates(map[string]any{"status": bizstatus.SiteBuildFailed, "error_message": "优化确认中断，产物已清理"}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", locked.ID).Updates(map[string]any{"status": status, "confirmed_build_id": nil, "error_message": "上次确认中断，临时产物已清理；可重新确认"}).Error)
	})
}
