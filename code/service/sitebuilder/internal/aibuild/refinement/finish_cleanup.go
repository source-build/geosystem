package refinement

import (
	"context"
	"fmt"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/consts/bizstatus"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func FinishStaleCleanup(ctx context.Context, db *gorm.DB, sessionID, buildID uint) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var session models.SiteRefinementSession
		result, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ? AND confirmed_build_id = ?", sessionID, "cleanup_pending", buildID).Take(&session))
		if err != nil {
			return err
		}
		if result.RowsAffected == 0 {
			return nil
		}
		var count int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRevision{}).Where("build_id = ?", buildID).Count(&count).Error); err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("构建已生成正式版本，不可标记清理完成")
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteBuild{}).Where("id = ? AND status <> ?", buildID, bizstatus.SiteBuildCompleted).
			Updates(map[string]any{"status": bizstatus.SiteBuildFailed, "error_message": "优化确认中断，产物已清理"}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", sessionID).
			Updates(map[string]any{"status": "stale", "confirmed_build_id": nil, "error_message": "基线版本已更新，临时构建已清理"}).Error)
	})
}
