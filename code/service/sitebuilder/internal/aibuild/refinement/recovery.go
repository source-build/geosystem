package refinement

import (
	"context"
	"fmt"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func Recover(ctx context.Context, db *gorm.DB, session *models.SiteRefinementSession) error {
	if session.Status != "billing_pending" {
		return fmt.Errorf("会话无需结算恢复")
	}
	runner := &Runner{DB: db, Session: *session}
	if err := runner.settleOutstanding(ctx); err != nil {
		return err
	}
	return fit.HandleGormQueryError(db.WithContext(ctx).Model(&models.SiteRefinementSession{}).
		Where("id = ? AND tenant_id = ? AND creator_user_id = ? AND status = ?", session.ID, session.TenantID, session.CreatorUserID, "billing_pending").
		Updates(map[string]any{"status": "active", "error_message": ""}).Error)
}
