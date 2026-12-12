package logic

import (
	"context"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type TenantAccountLogic struct {
	userpb.UnimplementedTenantAccountServer
	svcCtx *svc.ServiceContext
}

func NewTenantAccountLogic(svcCtx *svc.ServiceContext) *TenantAccountLogic {
	return &TenantAccountLogic{svcCtx: svcCtx}
}

func (t *TenantAccountLogic) CheckTenantBalance(ctx context.Context, req *userpb.CheckTenantBalanceRequest) (*userpb.CheckTenantBalanceResponse, error) {
	if req.TenantId == "" {
		return nil, errors.New("租户id不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("金额必须大于0")
	}

	var account models.TenantAccount
	tx, err := fit.HandleGormQueryErrorFromTx(t.svcCtx.DB.WithContext(ctx).Take(&account, "tenant_id = ?", req.TenantId))
	if err != nil {
		flog.Error("[rpc] query tenant account failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("租户账户不存在")
	}

	return &userpb.CheckTenantBalanceResponse{
		Code:       fres.StatusOK,
		Sufficient: account.Balance >= req.Amount,
		Balance:    account.Balance,
	}, nil
}

func (t *TenantAccountLogic) TenantPreDeduct(ctx context.Context, req *userpb.TenantPowerRequest) (*userpb.TenantPowerResponse, error) {
	if err := validateTenantPowerRequest(req); err != nil {
		return nil, err
	}
	return t.tenantPreDeductOrReturn(ctx, req, true)
}

func (t *TenantAccountLogic) ReturnTenantPreDeduct(ctx context.Context, req *userpb.TenantPowerRequest) (*userpb.TenantPowerResponse, error) {
	if err := validateTenantPowerRequest(req); err != nil {
		return nil, err
	}
	return t.tenantPreDeductOrReturn(ctx, req, false)
}

func isDiagnosisPowerBusiness(bizType string) bool {
	return bizType == "seo_diagnose_task" || bizType == "special_diagnose_capture"
}

func (t *TenantAccountLogic) tenantPreDeductOrReturn(ctx context.Context, req *userpb.TenantPowerRequest, deduct bool) (*userpb.TenantPowerResponse, error) {
	recordType := map[bool]biztype.TenantRecordType{true: biztype.TenantRecordPreDeduct, false: biztype.TenantRecordReturnPreDeduct}[deduct]
	if req.BizType != "" && req.BizId != "" {
		exists, err := t.tenantAccountOperationExists(ctx, req.TenantId, req.BizType, req.BizId, recordType)
		if err != nil {
			return nil, err
		}
		if exists {
			return &userpb.TenantPowerResponse{Code: fres.StatusOK}, nil
		}
	}

	var account models.TenantAccount
	tx, err := fit.HandleGormQueryErrorFromTx(t.svcCtx.DB.WithContext(ctx).Select("id, tenant_id, balance, freeze_amount, version").Take(&account, "tenant_id = ?", req.TenantId))
	if err != nil {
		flog.Error("[rpc] query tenant account failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("租户账户不存在")
	}

	if deduct {
		if account.Balance < req.Amount {
			return nil, errors.New("租户可用算力不足")
		}
	} else if !isDiagnosisPowerBusiness(req.BizType) {
		if account.FreezeAmount < req.Amount {
			return nil, errors.New("租户预扣金额不足")
		}
	}

	beforeBalance := account.Balance
	var afterBalance float64
	var statusText string
	if deduct {
		afterBalance = account.Balance - req.Amount
		statusText = "算力预扣款"
	} else {
		afterBalance = account.Balance + req.Amount
		statusText = "退回算力预扣款"
	}

	err = t.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if isDiagnosisPowerBusiness(req.BizType) {
			var locked models.TenantAccount
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, version").Take(&locked, account.ID).Error; err != nil {
				return err
			}
			var records []models.TenantAccountRecord
			if err := tx.Select("type").Where("tenant_id = ? AND biz_type = ? AND biz_id = ?", req.TenantId, req.BizType, req.BizId).Find(&records).Error; err != nil {
				return err
			}
			prepaid := false
			for _, record := range records {
				if record.Type == recordType {
					return nil
				}
				if record.Type == biztype.TenantRecordDeductFrozen || record.Type == biztype.TenantRecordReturnPreDeduct {
					return errors.New("SEO检测算力已结算或退回")
				}
				prepaid = prepaid || record.Type == biztype.TenantRecordPreDeduct
			}
			if !deduct && !prepaid {
				return tx.Create(&models.TenantAccountRecord{
					TenantId: req.TenantId, TenantAccount: account.ID, OperatorId: uint(req.OperatorId),
					OperatorRole: tenantOperatorRole(req.TenantId), AccountType: string(biztype.TenantAccountTypeBalance),
					RecordOn: idgen.GenerateTenantAccountRecordNo(), Type: recordType, Subject: req.Subject,
					BeforeBalance: account.Balance, AfterBalance: account.Balance,
					BeforeFreezeAmount: account.FreezeAmount, AfterFreezeAmount: account.FreezeAmount,
					BizType: req.BizType, BizId: req.BizId, StatusText: "取消未执行的SEO算力预扣",
				}).Error
			}
			if !deduct && account.FreezeAmount < req.Amount {
				return errors.New("租户预扣金额不足")
			}
		}
		result := tx.Model(&models.TenantAccount{}).
			Where("id = ? AND version = ?", account.ID, account.Version).
			Updates(map[string]any{
				"balance":       afterBalance,
				"freeze_amount": account.FreezeAmount + map[bool]float64{true: req.Amount, false: -req.Amount}[deduct],
				"version":       account.Version + 1,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("操作冲突，请重试")
		}

		return tx.Create(&models.TenantAccountRecord{
			TenantId:           req.TenantId,
			TenantAccount:      account.ID,
			RecordOn:           idgen.GenerateTenantAccountRecordNo(),
			OperatorId:         uint(req.OperatorId),
			OperatorRole:       tenantOperatorRole(req.TenantId),
			AccountType:        string(biztype.TenantAccountTypeBalance),
			Type:               recordType,
			Subject:            req.Subject,
			BeforeBalance:      beforeBalance,
			Amount:             map[bool]float64{true: -req.Amount, false: req.Amount}[deduct],
			AfterBalance:       afterBalance,
			BeforeFreezeAmount: account.FreezeAmount,
			AfterFreezeAmount:  account.FreezeAmount + map[bool]float64{true: req.Amount, false: -req.Amount}[deduct],
			BizType:            req.BizType,
			BizId:              req.BizId,
			StatusText:         statusText,
			Remarks:            req.Remarks,
		}).Error
	})
	if err != nil {
		flog.Error("tenant pre deduct or return failed", zap.Error(err))
		return nil, err
	}

	return &userpb.TenantPowerResponse{Code: fres.StatusOK}, nil
}

func (t *TenantAccountLogic) DeductTenantFrozen(ctx context.Context, req *userpb.TenantPowerRequest) (*userpb.TenantPowerResponse, error) {
	if err := validateTenantPowerRequest(req); err != nil {
		return nil, err
	}

	if req.BizType != "" && req.BizId != "" {
		exists, err := t.tenantAccountOperationExists(ctx, req.TenantId, req.BizType, req.BizId, biztype.TenantRecordDeductFrozen)
		if err != nil {
			return nil, err
		}
		if exists {
			return &userpb.TenantPowerResponse{Code: fres.StatusOK}, nil
		}
	}

	var account models.TenantAccount
	tx, err := fit.HandleGormQueryErrorFromTx(t.svcCtx.DB.WithContext(ctx).Select("id, tenant_id, balance, freeze_amount, total_consume, version").Take(&account, "tenant_id = ?", req.TenantId))
	if err != nil {
		flog.Error("[rpc] query tenant account failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("租户账户不存在")
	}
	if account.FreezeAmount < req.Amount {
		return nil, errors.New("租户冻结算力不足")
	}

	err = t.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if isDiagnosisPowerBusiness(req.BizType) {
			var locked models.TenantAccount
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id, version").Take(&locked, account.ID).Error; err != nil {
				return err
			}
			var records []models.TenantAccountRecord
			if err := tx.Select("type").Where("tenant_id = ? AND biz_type = ? AND biz_id = ?", req.TenantId, req.BizType, req.BizId).Find(&records).Error; err != nil {
				return err
			}
			prepaid := false
			for _, record := range records {
				if record.Type == biztype.TenantRecordDeductFrozen {
					return nil
				}
				if record.Type == biztype.TenantRecordReturnPreDeduct {
					return errors.New("SEO检测算力已退回")
				}
				prepaid = prepaid || record.Type == biztype.TenantRecordPreDeduct
			}
			if !prepaid {
				return errors.New("SEO检测尚未预扣")
			}
		}
		result := tx.Model(&models.TenantAccount{}).
			Where("id = ? AND version = ?", account.ID, account.Version).
			Updates(map[string]any{
				"freeze_amount": account.FreezeAmount - req.Amount,
				"total_consume": account.TotalConsume + req.Amount,
				"version":       account.Version + 1,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("操作冲突，请重试")
		}

		return tx.Create(&models.TenantAccountRecord{
			TenantId:           req.TenantId,
			TenantAccount:      account.ID,
			RecordOn:           idgen.GenerateTenantAccountRecordNo(),
			OperatorId:         uint(req.OperatorId),
			OperatorRole:       tenantOperatorRole(req.TenantId),
			AccountType:        string(biztype.TenantAccountTypeBalance),
			Type:               biztype.TenantRecordDeductFrozen,
			Subject:            req.Subject,
			BeforeBalance:      account.Balance,
			Amount:             -req.Amount,
			AfterBalance:       account.Balance,
			BeforeFreezeAmount: account.FreezeAmount,
			AfterFreezeAmount:  account.FreezeAmount - req.Amount,
			BizType:            req.BizType,
			BizId:              req.BizId,
			StatusText:         "租户算力扣除成功",
			Remarks:            req.Remarks,
		}).Error
	})
	if err != nil {
		flog.Error("deduct tenant frozen failed", zap.Error(err))
		return nil, err
	}

	return &userpb.TenantPowerResponse{Code: fres.StatusOK}, nil
}

func validateTenantPowerRequest(req *userpb.TenantPowerRequest) error {
	if req.TenantId == "" {
		return errors.New("租户id不能为空")
	}
	if req.OperatorId <= 0 {
		return errors.New("操作人id不能为空")
	}
	if req.Amount <= 0 {
		return errors.New("金额必须大于0")
	}
	return nil
}

func tenantOperatorRole(tenantId string) string {
	if tenantId == "000000" {
		return string(biztype.TenantOperatorMaster)
	}
	return string(biztype.TenantOperatorSelf)
}

func (t *TenantAccountLogic) tenantAccountOperationExists(ctx context.Context, tenantId, bizType, bizId string, recordType biztype.TenantRecordType) (bool, error) {
	var count int64
	if err := fit.HandleGormQueryError(t.svcCtx.DB.WithContext(ctx).Model(&models.TenantAccountRecord{}).
		Where("tenant_id = ? AND biz_type = ? AND biz_id = ? AND type = ?", tenantId, bizType, bizId, recordType).
		Count(&count).Error); err != nil {
		return false, err
	}
	return count > 0, nil
}
