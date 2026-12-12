package adminlogic

import (
	"context"
	"fmt"
	"math"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/aibuild/billing"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/adminreq"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type RefinementLogic struct {
	PG  *gorm.DB
	Ctx context.Context
}

// ListPendingCalls 列出待人工核对的模型调用
func (l *RefinementLogic) ListPendingCalls(req adminreq.ListRefinementReviewRequest) (any, error) {
	query := l.PG.Model(&models.SiteRefinementCall{})
	if req.Scope == "history" {
		query = query.Where("billing_status = ?", "settled")
	} else {
		query = query.Where("billing_status <> ? AND session_id IN (?)", "settled", l.PG.Model(&models.SiteRefinementSession{}).Select("id").Where("status = ?", "billing_pending"))
	}
	var total int64
	if err := fit.HandleGormQueryError(query.Count(&total).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询待核账调用失败")
	}
	var calls []models.SiteRefinementCall
	if err := fit.HandleGormQueryError(query.Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&calls).Error); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询待核账调用失败")
	}
	rows := make([]fit.H, 0, len(calls))
	if len(calls) > 0 {
		ids := make([]uint, 0, len(calls))
		for _, call := range calls {
			ids = append(ids, call.SessionID)
		}
		var sessions []models.SiteRefinementSession
		if err := fit.HandleGormQueryError(l.PG.Where("id IN ?", ids).Find(&sessions).Error); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "查询待核账会话失败")
		}
		byID := make(map[uint]models.SiteRefinementSession, len(sessions))
		for _, session := range sessions {
			byID[session.ID] = session
		}
		for _, call := range calls {
			session := byID[call.SessionID]
			rows = append(rows, fit.H{
				"call_id": call.ID, "session_id": call.SessionID, "turn_id": call.TurnID,
				"project_id": session.ProjectID, "tenant_id": session.TenantID, "creator_user_id": session.CreatorUserID,
				"session_status": session.Status, "price_per_million": call.PricePerMillion,
				"session_total_tokens": session.TotalTokens, "session_deduct_amount": session.DeductAmount,
				"reserved_amount": call.ReservedAmount, "billing_status": call.BillingStatus, "billing_error": call.BillingError,
				"prompt_tokens": call.PromptTokens, "completion_tokens": call.CompletionTokens, "total_tokens": call.TotalTokens,
				"reviewed_by": call.ReviewedBy, "review_note": call.ReviewNote, "created_at": call.CreatedAt,
			})
		}
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "查询成功", Result: fit.H{"total": total, "rows": rows}}, nil
}

// ReviewCall 核对单次模型调用并结算或退款
func (l *RefinementLogic) ReviewCall(callID uint, operatorID uint, req adminreq.ReviewRefinementCallRequest) (any, error) {
	var call models.SiteRefinementCall
	var session models.SiteRefinementSession
	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", callID).Take(&call))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if call.BillingStatus != "reserved" && call.BillingStatus != "unknown" {
			return fmt.Errorf("该调用无需人工核账")
		}
		result, queryErr = fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", call.SessionID).Take(&session))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("优化会话不存在")
		}
		return nil
	}); err != nil {
		if err == gorm.ErrRecordNotFound {
			return fres.ClientErrResp(fres.StatusClientErr, "模型调用不存在")
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "查询核账调用失败")
	}

	promptTokens, completionTokens, totalTokens := req.PromptTokens, req.CompletionTokens, req.TotalTokens
	if promptTokens < 0 || completionTokens < 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "Token数量不能为负数")
	}
	if totalTokens == 0 && (promptTokens > 0 || completionTokens > 0) {
		totalTokens = promptTokens + completionTokens
	}
	consumed, returned := 0.0, call.ReservedAmount
	if req.Action == "consume" {
		if totalTokens <= 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "判定为已消耗时必须提供Token数量")
		}
		if (promptTokens > 0 || completionTokens > 0) && promptTokens+completionTokens != totalTokens {
			return fres.ClientErrResp(fres.StatusClientErr, "Token数量与输入输出合计不一致")
		}
		consumed = math.Round((billing.RefinementAmount(session.TotalTokens+totalTokens, call.PricePerMillion)-session.DeductAmount)*100) / 100
		if consumed < 0 || consumed > call.ReservedAmount {
			return fres.ClientErrResp(fres.StatusClientErr, "按录入Token计算的费用超出预占额度，请核对供应商用量")
		}
		returned = math.Round((call.ReservedAmount-consumed)*100) / 100
	}
	if req.Action == "consume" {
		if err := billing.RefinementDeductFrozen(l.Ctx, session.CreatorUserID, call.ID, consumed); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "划扣实际消耗失败："+err.Error())
		}
	}
	if err := billing.RefinementReturnDeduct(l.Ctx, session.CreatorUserID, call.ID, returned); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "退回预占差额失败："+err.Error())
	}
	if err := l.PG.Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"prompt_tokens": promptTokens, "completion_tokens": completionTokens, "total_tokens": totalTokens,
			"consumed_amount": consumed, "returned_amount": returned,
			"billing_status": "settled", "reviewed_by": operatorID, "review_note": req.Note,
		}
		result, queryErr := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", call.ID).Take(&call))
		if queryErr != nil {
			return queryErr
		}
		if result.RowsAffected == 0 || (call.BillingStatus != "reserved" && call.BillingStatus != "unknown") {
			return nil
		}
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("id = ?", call.ID).Updates(updates).Error); err != nil {
			return err
		}
		if req.Action == "consume" {
			if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ?", call.SessionID).Updates(map[string]any{
				"prompt_tokens":     session.PromptTokens + promptTokens,
				"completion_tokens": session.CompletionTokens + completionTokens,
				"total_tokens":      session.TotalTokens + totalTokens,
				"deduct_amount":     math.Round((session.DeductAmount+consumed)*100) / 100,
			}).Error); err != nil {
				return err
			}
		}
		var pending int64
		if err := fit.HandleGormQueryError(tx.Model(&models.SiteRefinementCall{}).Where("session_id = ? AND billing_status <> ?", call.SessionID, "settled").Count(&pending).Error); err != nil {
			return err
		}
		if pending == 0 {
			return fit.HandleGormQueryError(tx.Model(&models.SiteRefinementSession{}).Where("id = ? AND status = ?", call.SessionID, "billing_pending").Updates(map[string]any{"status": "active", "error_message": ""}).Error)
		}
		return nil
	}); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "核账结果写库失败，请勿重复变更金额后重试")
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "核账完成", Result: fit.H{"call_id": call.ID, "consumed_amount": consumed, "returned_amount": returned}}, nil
}
