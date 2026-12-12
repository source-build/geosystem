package logic

import (
	"context"
	"errors"
	"github.com/source-build/go-fit/fres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"math"
	"sourcebuild.cn/code/microservices/internal/accountscope"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"strings"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/models"
)

var errUserAccountMissing = errors.New("用户账户不存在")

func (u *UserAccountLogic) featureTenantOwner(ctx context.Context, userID uint64) (string, error) {
	var tenant models.Tenant
	_, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Select("tenant_id").Take(&tenant, "user_id = ?", userID))
	return tenant.TenantId, err
}

func (u *UserAccountLogic) featureTenantPower(ctx context.Context, req *userpb.PreDeductRequest, operation biztype.TenantRecordType, apply func(*TenantAccountLogic, context.Context, *userpb.TenantPowerRequest) (*userpb.TenantPowerResponse, error)) (*userpb.PreDeductResponse, error) {
	switch req.BizType {
	case "ai_creation_task", "ai_distillation_extension", "ai_distillation_extension_finish", "submission_single_media_order", "smart_publish_task":
	default:
		return nil, errUserAccountMissing
	}
	if req.BizId == "" {
		return nil, errUserAccountMissing
	}
	tenantID, err := u.featureTenantOwner(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if tenantID == "" {
		return nil, errUserAccountMissing
	}
	reservation, _, _ := strings.Cut(req.BizId, ":")
	bizID := req.BizId
	if parent := accountscope.ReservationID(ctx); operation != biztype.TenantRecordPreDeduct && parent != "" {
		reservation = parent
		bizID = parent + ":" + bizID
	}
	if reservation == "" || len(bizID) > 64 {
		return nil, errors.New("业务预扣编号无效")
	}
	bizType := req.BizType
	if bizType == "ai_distillation_extension_finish" {
		bizType = "ai_distillation_extension"
	}
	var response *userpb.TenantPowerResponse
	err = u.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var account models.TenantAccount
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Take(&account, "tenant_id = ?", tenantID).Error; err != nil {
			return err
		}
		if operation != biztype.TenantRecordPreDeduct {
			alreadyApplied, err := featureSettlementCheck(tx, tenantID, req.UserId, bizType, bizID, reservation, operation, req.Amount)
			if err != nil {
				return err
			}
			if alreadyApplied {
				response = &userpb.TenantPowerResponse{Code: fres.StatusOK}
				return nil
			}
		}
		scopedSvc := *u.svcCtx
		scopedSvc.DB = tx
		var err error
		response, err = apply(NewTenantAccountLogic(&scopedSvc), ctx, &userpb.TenantPowerRequest{
			TenantId: tenantID, OperatorId: req.UserId, Amount: req.Amount,
			Subject: req.Subject, BizType: bizType, BizId: bizID, Remarks: req.Remarks,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return &userpb.PreDeductResponse{Code: response.Code}, nil
}

func featureSettlementCheck(tx *gorm.DB, tenantID string, userID uint64, bizType, bizID, reservation string, operation biztype.TenantRecordType, amount float64) (bool, error) {
	var records []models.TenantAccountRecord
	if err := fit.HandleGormQueryError(tx.Select("biz_id", "type", "amount").Where(
		"tenant_id = ? AND operator_id = ? AND biz_type = ? AND (biz_id = ? OR LEFT(biz_id, ?) = ?)",
		tenantID, userID, bizType, reservation, len(reservation)+1, reservation+":",
	).Find(&records).Error); err != nil {
		return false, err
	}
	cents := func(n float64) int64 { return int64(math.Round(n * 100)) }
	var available int64
	for _, record := range records {
		if record.BizId == bizID && record.Type == operation {
			if cents(math.Abs(record.Amount)) != cents(amount) {
				return false, errors.New("结算金额与原流水不一致")
			}
			return true, nil
		}
		switch record.Type {
		case biztype.TenantRecordPreDeduct:
			available += cents(math.Abs(record.Amount))
		case biztype.TenantRecordReturnPreDeduct, biztype.TenantRecordDeductFrozen:
			available -= cents(math.Abs(record.Amount))
		}
	}
	if available < cents(amount) {
		return false, errors.New("该任务的预扣算力不足")
	}
	return false, nil
}
