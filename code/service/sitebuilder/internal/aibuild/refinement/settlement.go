package refinement

import (
	"context"
	"fmt"
	"math"

	"github.com/source-build/go-fit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (r *Runner) settleOutstanding(ctx context.Context) error {
	var calls []models.SiteRefinementCall
	if err := fit.HandleGormQueryError(r.DB.WithContext(ctx).Where("session_id = ? AND billing_status <> ?", r.Session.ID, "settled").Order("id").Find(&calls).Error); err != nil {
		return err
	}
	for i := range calls {
		switch calls[i].BillingStatus {
		case "created", "reserve_pending":
			if err := r.cancelUnstartedCall(ctx, &calls[i]); err != nil {
				return err
			}
		case "usage_recorded", "consumed", "returned":
			if err := r.settleCall(ctx, &calls[i]); err != nil {
				return err
			}
		default:
			return fmt.Errorf("存在未核对的模型调用 %d，暂不能继续优化", calls[i].ID)
		}
	}
	return nil
}

func (r *Runner) settleCall(ctx context.Context, call *models.SiteRefinementCall) error {
	if call.BillingStatus == "usage_recorded" {
		if err := billing.RefinementDeductFrozen(ctx, r.Session.CreatorUserID, call.ID, call.ConsumedAmount); err != nil {
			return r.billingFailure(call, err)
		}
		if err := fit.HandleGormQueryError(r.DB.WithContext(ctx).Model(&models.SiteRefinementCall{}).Where("id = ? AND billing_status = ?", call.ID, "usage_recorded").Update("billing_status", "consumed").Error); err != nil {
			return err
		}
		call.BillingStatus = "consumed"
	}
	if call.BillingStatus == "consumed" {
		if err := billing.RefinementReturnDeduct(ctx, r.Session.CreatorUserID, call.ID, call.ReturnedAmount); err != nil {
			return r.billingFailure(call, err)
		}
		if err := fit.HandleGormQueryError(r.DB.WithContext(ctx).Model(&models.SiteRefinementCall{}).Where("id = ? AND billing_status = ?", call.ID, "consumed").Update("billing_status", "returned").Error); err != nil {
			return err
		}
		call.BillingStatus = "returned"
	}
	if call.BillingStatus != "returned" {
		return fmt.Errorf("账务状态不允许结算")
	}
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked models.SiteRefinementCall
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND session_id = ?", call.ID, r.Session.ID).Take(&locked).Error); err != nil {
			return err
		}
		if locked.BillingStatus == "settled" {
			return nil
		}
		if locked.BillingStatus != "returned" {
			return fmt.Errorf("账务状态已变更")
		}
		var session models.SiteRefinementSession
		if err := fit.HandleGormQueryError(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", r.Session.ID).Take(&session).Error); err != nil {
			return err
		}
		nextAmount := math.Round((session.DeductAmount+locked.ConsumedAmount)*100) / 100
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", session.ID).Updates(map[string]any{
			"prompt_tokens":     session.PromptTokens + locked.PromptTokens,
			"completion_tokens": session.CompletionTokens + locked.CompletionTokens,
			"total_tokens":      session.TotalTokens + locked.TotalTokens,
			"deduct_amount":     nextAmount,
		}).Error); err != nil {
			return err
		}
		return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("id = ?", call.ID).Updates(map[string]any{"billing_status": "settled", "billing_error": ""}).Error)
	})
	if err != nil {
		return err
	}
	r.Session.PromptTokens += call.PromptTokens
	r.Session.CompletionTokens += call.CompletionTokens
	r.Session.TotalTokens += call.TotalTokens
	r.Session.DeductAmount = math.Round((r.Session.DeductAmount+call.ConsumedAmount)*100) / 100
	return nil
}

func (r *Runner) billingFailure(call *models.SiteRefinementCall, cause error) error {
	_ = r.DB.WithContext(context.Background()).Model(&models.SiteRefinementCall{}).Where("id = ?", call.ID).Update("billing_error", cause.Error()).Error
	return cause
}
