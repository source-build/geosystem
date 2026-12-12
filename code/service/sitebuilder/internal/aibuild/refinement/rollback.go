package refinement

import (
	"context"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (r *Runner) cancelUnstartedCall(ctx context.Context, call *models.SiteRefinementCall) error {
	if err := billing.RefinementReturnDeduct(ctx, r.Session.CreatorUserID, call.ID, call.ReservedAmount); err != nil {
		return err
	}
	return fit.HandleGormQueryError(r.DB.WithContext(ctx).Model(&models.SiteRefinementCall{}).
		Where("id = ? AND session_id = ? AND billing_status IN ?", call.ID, r.Session.ID, []string{"created", "reserve_pending"}).
		Updates(map[string]any{"billing_status": "settled", "returned_amount": call.ReservedAmount, "billing_error": ""}).Error)
}
