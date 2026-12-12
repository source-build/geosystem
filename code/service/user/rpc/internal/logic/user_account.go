package logic

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sourcebuild.cn/code/microservices/internal/accountscope"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

type UserAccountLogic struct {
	userpb.UnimplementedUserAccountServer
	svcCtx *svc.ServiceContext
}

func NewUserAccountLogic(svcCtx *svc.ServiceContext) *UserAccountLogic {
	return &UserAccountLogic{svcCtx: svcCtx}
}

func (u *UserAccountLogic) CheckBalance(ctx context.Context, req *userpb.CheckBalanceRequest) (*userpb.CheckBalanceResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("金额必须大于0")
	}

	var account models.UserAccount
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Take(&account, "user_id = ?", req.UserId))
	if err != nil {
		flog.Error("[rpc] query user account failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		if accountscope.IsFeatureBalance(ctx) {
			tenantID, err := u.featureTenantOwner(ctx, req.UserId)
			if err != nil {
				return nil, err
			}
			if tenantID != "" {
				resp, err := NewTenantAccountLogic(u.svcCtx).CheckTenantBalance(ctx, &userpb.CheckTenantBalanceRequest{TenantId: tenantID, Amount: req.Amount})
				if err != nil {
					return nil, err
				}
				return &userpb.CheckBalanceResponse{Code: resp.Code, Sufficient: resp.Sufficient, Balance: resp.Balance}, nil
			}
		}
		return nil, errUserAccountMissing
	}

	return &userpb.CheckBalanceResponse{
		Code:       fres.StatusOK,
		Sufficient: account.Balance >= req.Amount,
		Balance:    account.Balance,
	}, nil
}

func (u *UserAccountLogic) GetBalance(ctx context.Context, req *userpb.GetBalanceRequest) (*userpb.GetBalanceResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}
	var account models.UserAccount
	tx, err := fit.HandleGormQueryErrorFromTx(u.svcCtx.DB.WithContext(ctx).Take(&account, "user_id = ?", req.UserId))
	if err != nil {
		flog.Error("[rpc] query user account failed", zap.Error(err))
		return nil, err
	}
	if tx.RowsAffected == 0 {
		return nil, errors.New("用户账户不存在")
	}
	return &userpb.GetBalanceResponse{
		Code:    fres.StatusOK,
		Balance: account.Balance,
	}, nil
}

func (u *UserAccountLogic) PreDeduct(ctx context.Context, req *userpb.PreDeductRequest) (*userpb.PreDeductResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("金额必须大于0")
	}

	response, err := u.preDeductOrReturn(ctx, req.UserId, req.Amount, req.Subject, req.BizType, req.BizId, req.Remarks, true)
	if errors.Is(err, errUserAccountMissing) {
		return u.featureTenantPower(ctx, req, biztype.TenantRecordPreDeduct, (*TenantAccountLogic).TenantPreDeduct)
	}
	return response, err
}

func (u *UserAccountLogic) ReturnPreDeduct(ctx context.Context, req *userpb.PreDeductRequest) (*userpb.PreDeductResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("金额必须大于0")
	}

	response, err := u.preDeductOrReturn(ctx, req.UserId, req.Amount, req.Subject, req.BizType, req.BizId, req.Remarks, false)
	if errors.Is(err, errUserAccountMissing) {
		return u.featureTenantPower(ctx, req, biztype.TenantRecordReturnPreDeduct, (*TenantAccountLogic).ReturnTenantPreDeduct)
	}
	return response, err
}

func (u *UserAccountLogic) DeductFrozen(ctx context.Context, req *userpb.PreDeductRequest) (*userpb.PreDeductResponse, error) {
	if req.UserId <= 0 {
		return nil, errors.New("用户id不能为空")
	}
	if req.Amount <= 0 {
		return nil, errors.New("金额必须大于0")
	}
	err := u.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var account models.UserAccount
		accountTx, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id, tenant_id, freeze_amount, outcome, balance, version").Take(&account, "user_id = ?", req.UserId))
		if err != nil {
			return err
		}
		if accountTx.RowsAffected == 0 {
			return errUserAccountMissing
		}
		if req.BizType == "site_build" || isDiagnosisPowerBusiness(req.BizType) {
			done, err := checkFrozenAccountOperation(tx, &account, req.UserId, req.Amount, req.BizType, req.BizId, req.Subject, req.Remarks, biztype.UserAccountRecordTypeDeductFrozen)
			if err != nil || done {
				return err
			}
		} else if req.BizType != "" && req.BizId != "" {
			var count int64
			if err := fit.HandleGormQueryError(tx.Model(&models.UserAccountRecord{}).
				Where("user_id = ? AND biz_type = ? AND biz_id = ? AND type = ?", req.UserId, req.BizType, req.BizId, biztype.UserAccountRecordTypeDeductFrozen).
				Count(&count).Error); err != nil {
				return err
			}
			if count > 0 {
				return nil
			}
		}
		if account.FreezeAmount < req.Amount {
			return errors.New("冻结金额不足")
		}
		result := tx.Model(&models.UserAccount{}).Where("id = ? AND version = ?", account.ID, account.Version).
			Updates(map[string]any{"freeze_amount": account.FreezeAmount - req.Amount, "outcome": account.Outcome + req.Amount, "version": account.Version + 1})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("操作失败，请重试")
		}
		return tx.Create(&models.UserAccountRecord{
			UserId: uint(req.UserId), UserAccountId: account.ID, TenantId: account.TenantId,
			RecordOn: idgen.GenerateUserAccountRecordNo(), Subject: req.Subject,
			BeforeBalance: account.Balance, Amount: -req.Amount, AfterBalance: account.Balance,
			BizType: req.BizType, BizId: req.BizId, Type: biztype.UserAccountRecordTypeDeductFrozen,
			StatusText: "算力扣除成功", Remarks: req.Remarks,
		}).Error
	})
	if errors.Is(err, errUserAccountMissing) {
		return u.featureTenantPower(ctx, req, biztype.TenantRecordDeductFrozen, (*TenantAccountLogic).DeductTenantFrozen)
	}
	if err != nil {
		flog.Error("deduct frozen failed", zap.Error(err))
		return nil, err
	}
	return &userpb.PreDeductResponse{Code: fres.StatusOK}, nil
}

func (u *UserAccountLogic) FreezeTenantRefundPower(ctx context.Context, req *userpb.SubmissionRefundPowerRequest) (*userpb.SubmissionRefundPowerResponse, error) {
	if err := validateSubmissionRefundPowerRequest(req); err != nil {
		return nil, err
	}

	err := u.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		done, err := tenantRefundOperationExists(tx, req.OperationId, biztype.TenantRecordSubmissionRefundFreeze)
		if err != nil || done {
			return err
		}

		var account models.TenantAccount
		accountTx, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, tenant_id, balance, freeze_amount, version").Take(&account, "tenant_id = ?", req.TenantId))
		if err != nil {
			return err
		}
		if accountTx.RowsAffected == 0 {
			return errors.New("租户账户不存在")
		}
		if account.Balance < req.Amount {
			return errors.New("租户可用算力不足")
		}

		result := tx.Model(&models.TenantAccount{}).
			Where("id = ? AND version = ?", account.ID, account.Version).
			Updates(map[string]any{
				"balance":       account.Balance - req.Amount,
				"freeze_amount": account.FreezeAmount + req.Amount,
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
			OperationId:        req.OperationId,
			OperatorId:         uint(req.UserId),
			OperatorRole:       string(biztype.TenantOperatorSystem),
			AccountType:        string(biztype.TenantAccountTypeBalance),
			Type:               biztype.TenantRecordSubmissionRefundFreeze,
			Subject:            req.Subject,
			BeforeBalance:      account.Balance,
			Amount:             -req.Amount,
			AfterBalance:       account.Balance - req.Amount,
			BeforeFreezeAmount: account.FreezeAmount,
			AfterFreezeAmount:  account.FreezeAmount + req.Amount,
			BizType:            req.BizType,
			BizId:              req.BizId,
			StatusText:         "成功",
			Remarks:            req.Remarks,
		}).Error
	})
	if err != nil {
		flog.Error("freeze tenant submission refund power failed", zap.Error(err))
		return nil, err
	}

	return &userpb.SubmissionRefundPowerResponse{Code: fres.StatusOK}, nil
}

func (u *UserAccountLogic) ReleaseTenantRefundPower(ctx context.Context, req *userpb.SubmissionRefundPowerRequest) (*userpb.SubmissionRefundPowerResponse, error) {
	if err := validateSubmissionRefundPowerRequest(req); err != nil {
		return nil, err
	}

	err := u.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		done, err := tenantRefundOperationExists(tx, req.OperationId, biztype.TenantRecordSubmissionRefundRelease)
		if err != nil || done {
			return err
		}

		var account models.TenantAccount
		accountTx, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, tenant_id, balance, freeze_amount, version").Take(&account, "tenant_id = ?", req.TenantId))
		if err != nil {
			return err
		}
		if accountTx.RowsAffected == 0 {
			return errors.New("租户账户不存在")
		}
		if account.FreezeAmount < req.Amount {
			return errors.New("租户冻结算力不足")
		}

		result := tx.Model(&models.TenantAccount{}).
			Where("id = ? AND version = ?", account.ID, account.Version).
			Updates(map[string]any{
				"balance":       account.Balance + req.Amount,
				"freeze_amount": account.FreezeAmount - req.Amount,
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
			OperationId:        req.OperationId,
			OperatorId:         uint(req.UserId),
			OperatorRole:       string(biztype.TenantOperatorSystem),
			AccountType:        string(biztype.TenantAccountTypeBalance),
			Type:               biztype.TenantRecordSubmissionRefundRelease,
			Subject:            req.Subject,
			BeforeBalance:      account.Balance,
			Amount:             req.Amount,
			AfterBalance:       account.Balance + req.Amount,
			BeforeFreezeAmount: account.FreezeAmount,
			AfterFreezeAmount:  account.FreezeAmount - req.Amount,
			BizType:            req.BizType,
			BizId:              req.BizId,
			StatusText:         "成功",
			Remarks:            req.Remarks,
		}).Error
	})
	if err != nil {
		flog.Error("release tenant submission refund power failed", zap.Error(err))
		return nil, err
	}

	return &userpb.SubmissionRefundPowerResponse{Code: fres.StatusOK}, nil
}

func (u *UserAccountLogic) SettleSubmissionRefund(ctx context.Context, req *userpb.SubmissionRefundPowerRequest) (*userpb.SubmissionRefundPowerResponse, error) {
	if err := validateSubmissionRefundPowerRequest(req); err != nil {
		return nil, err
	}

	err := u.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		done, err := tenantRefundOperationExists(tx, req.OperationId, biztype.TenantRecordSubmissionRefundSettle)
		if err != nil || done {
			return err
		}

		var tenantAccount models.TenantAccount
		tenantTx, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, tenant_id, balance, freeze_amount, total_consume, version").Take(&tenantAccount, "tenant_id = ?", req.TenantId))
		if err != nil {
			return err
		}
		if tenantTx.RowsAffected == 0 {
			return errors.New("租户账户不存在")
		}
		if tenantAccount.FreezeAmount < req.Amount {
			return errors.New("租户冻结算力不足")
		}

		var userAccount models.UserAccount
		userTx, err := fit.HandleGormQueryErrorFromTx(tx.Select("id, user_id, tenant_id, balance, freeze_amount, outcome, version").Take(&userAccount, "user_id = ? AND tenant_id = ?", req.UserId, req.TenantId))
		if err != nil {
			return err
		}
		if userTx.RowsAffected == 0 {
			return errors.New("用户账户不存在")
		}
		if userAccount.Outcome < req.Amount {
			return errors.New("用户累计支出不足")
		}

		result := tx.Model(&models.TenantAccount{}).
			Where("id = ? AND version = ?", tenantAccount.ID, tenantAccount.Version).
			Updates(map[string]any{
				"freeze_amount": tenantAccount.FreezeAmount - req.Amount,
				"total_consume": tenantAccount.TotalConsume + req.Amount,
				"version":       tenantAccount.Version + 1,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("操作冲突，请重试")
		}

		result = tx.Model(&models.UserAccount{}).
			Where("id = ? AND version = ?", userAccount.ID, userAccount.Version).
			Updates(map[string]any{
				"balance": userAccount.Balance + req.Amount,
				"outcome": userAccount.Outcome - req.Amount,
				"version": userAccount.Version + 1,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("操作冲突，请重试")
		}

		if err := tx.Create(&models.TenantAccountRecord{
			TenantId:           req.TenantId,
			TenantAccount:      tenantAccount.ID,
			RecordOn:           idgen.GenerateTenantAccountRecordNo(),
			OperationId:        req.OperationId,
			OperatorId:         uint(req.UserId),
			OperatorRole:       string(biztype.TenantOperatorSystem),
			AccountType:        string(biztype.TenantAccountTypeBalance),
			Type:               biztype.TenantRecordSubmissionRefundSettle,
			Subject:            req.Subject,
			BeforeBalance:      tenantAccount.Balance,
			Amount:             -req.Amount,
			AfterBalance:       tenantAccount.Balance,
			BeforeFreezeAmount: tenantAccount.FreezeAmount,
			AfterFreezeAmount:  tenantAccount.FreezeAmount - req.Amount,
			BizType:            req.BizType,
			BizId:              req.BizId,
			StatusText:         "成功",
			Remarks:            req.Remarks,
		}).Error; err != nil {
			return err
		}

		return tx.Create(&models.UserAccountRecord{
			UserId:             uint(req.UserId),
			UserAccountId:      userAccount.ID,
			TenantId:           req.TenantId,
			RecordOn:           idgen.GenerateUserAccountRecordNo(),
			OperationId:        req.OperationId,
			Subject:            req.Subject,
			BeforeBalance:      userAccount.Balance,
			Amount:             req.Amount,
			AfterBalance:       userAccount.Balance + req.Amount,
			BeforeFreezeAmount: userAccount.FreezeAmount,
			AfterFreezeAmount:  userAccount.FreezeAmount,
			BizType:            req.BizType,
			BizId:              req.BizId,
			Type:               biztype.UserAccountRecordTypeRefund,
			StatusText:         "算力退款成功",
			Remarks:            req.Remarks,
		}).Error
	})
	if err != nil {
		flog.Error("settle submission refund failed", zap.Error(err))
		return nil, err
	}

	return &userpb.SubmissionRefundPowerResponse{Code: fres.StatusOK}, nil
}

func validateSubmissionRefundPowerRequest(req *userpb.SubmissionRefundPowerRequest) error {
	if req.TenantId == "" {
		return errors.New("租户id不能为空")
	}
	if req.UserId <= 0 {
		return errors.New("用户id不能为空")
	}
	if req.Amount <= 0 {
		return errors.New("金额必须大于0")
	}
	if req.OperationId == "" {
		return errors.New("操作id不能为空")
	}
	return nil
}

func tenantRefundOperationExists(tx *gorm.DB, operationId string, recordType biztype.TenantRecordType) (bool, error) {
	var count int64
	if err := fit.HandleGormQueryError(tx.Model(&models.TenantAccountRecord{}).
		Where("operation_id = ? AND type = ?", operationId, recordType).
		Count(&count).Error); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (u *UserAccountLogic) preDeductOrReturn(ctx context.Context, userId uint64, amount float64, subject, bizType, bizId, remarks string, deduct bool) (*userpb.PreDeductResponse, error) {
	recordType := map[bool]biztype.UserAccountRecordType{true: biztype.UserAccountRecordTypePreDeduct, false: biztype.UserAccountRecordTypeReturnPreDeduct}[deduct]
	err := u.svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var account models.UserAccount
		accountTx, err := fit.HandleGormQueryErrorFromTx(tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&account, "user_id = ?", userId))
		if err != nil {
			return err
		}
		if accountTx.RowsAffected == 0 {
			return errUserAccountMissing
		}
		if bizType == "site_build" || isDiagnosisPowerBusiness(bizType) {
			done, err := checkFrozenAccountOperation(tx, &account, userId, amount, bizType, bizId, subject, remarks, recordType)
			if err != nil || done {
				return err
			}
		} else if bizType != "" && bizId != "" {
			var count int64
			if err := fit.HandleGormQueryError(tx.Model(&models.UserAccountRecord{}).
				Where("user_id = ? AND biz_type = ? AND biz_id = ? AND type = ?", userId, bizType, bizId, recordType).
				Count(&count).Error); err != nil {
				return err
			}
			if count > 0 {
				return nil
			}
		}
		if bizType == "site_refinement_agent" && bizId != "" {
			var opposite int64
			oppositeType := biztype.UserAccountRecordTypePreDeduct
			if deduct {
				oppositeType = biztype.UserAccountRecordTypeReturnPreDeduct
			}
			if err := fit.HandleGormQueryError(tx.Model(&models.UserAccountRecord{}).
				Where("user_id = ? AND biz_type = ? AND biz_id = ? AND type = ?", userId, bizType, bizId, oppositeType).
				Count(&opposite).Error); err != nil {
				return err
			}
			if deduct && opposite > 0 {
				return nil
			}
			if !deduct && opposite == 0 {
				return tx.Create(&models.UserAccountRecord{
					UserId: uint(userId), UserAccountId: account.ID, TenantId: account.TenantId,
					RecordOn: idgen.GenerateUserAccountRecordNo(), Subject: subject,
					BeforeBalance: account.Balance, Amount: 0, AfterBalance: account.Balance,
					BizType: bizType, BizId: bizId, Type: recordType,
					StatusText: "取消未执行的算力预扣", Remarks: remarks,
				}).Error
			}
		}
		if deduct && account.Balance < amount {
			return errors.New("可用算力不足")
		}
		if !deduct && account.FreezeAmount < amount {
			return errors.New("预扣金额不足")
		}
		afterBalance := account.Balance + amount
		statusText := "退回算力预扣款"
		recordAmount := amount
		freezeDelta := -amount
		if deduct {
			afterBalance = account.Balance - amount
			statusText = "算力预扣款"
			recordAmount = -amount
			freezeDelta = amount
		}
		result := tx.Model(&models.UserAccount{}).Where("id = ? AND version = ?", account.ID, account.Version).
			Updates(map[string]any{"balance": afterBalance, "freeze_amount": account.FreezeAmount + freezeDelta, "version": account.Version + 1})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("操作失败，请重试")
		}
		return tx.Create(&models.UserAccountRecord{
			UserId: uint(userId), UserAccountId: account.ID, TenantId: account.TenantId,
			RecordOn: idgen.GenerateUserAccountRecordNo(), Subject: subject,
			BeforeBalance: account.Balance, Amount: recordAmount, AfterBalance: afterBalance,
			BizType: bizType, BizId: bizId, Type: recordType, StatusText: statusText, Remarks: remarks,
		}).Error
	})
	if err != nil {
		if !errors.Is(err, errUserAccountMissing) {
			flog.Error("[rpc] pre-deduct or return failed", zap.Error(err))
		}
		return nil, err
	}
	return &userpb.PreDeductResponse{Code: fres.StatusOK}, nil
}

func checkFrozenAccountOperation(tx *gorm.DB, account *models.UserAccount, userID uint64, amount float64, bizType, bizID, subject, remarks string, operation biztype.UserAccountRecordType) (bool, error) {
	if strings.TrimSpace(bizID) == "" || len(bizID) > 64 || math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 || amount > 99999999.99 || math.Abs(amount*100-math.Round(amount*100)) > 0.000001 {
		return false, errors.New("任务业务标识或金额不正确")
	}
	var records []models.UserAccountRecord
	if err := fit.HandleGormQueryError(tx.Select("id, user_account_id, tenant_id, type, amount, remarks").
		Where("user_id = ? AND biz_type = ? AND biz_id = ? AND type IN ?", userID, bizType, bizID,
			[]biztype.UserAccountRecordType{biztype.UserAccountRecordTypePreDeduct, biztype.UserAccountRecordTypeReturnPreDeduct, biztype.UserAccountRecordTypeDeductFrozen}).Find(&records).Error); err != nil {
		return false, err
	}
	byType := map[biztype.UserAccountRecordType]models.UserAccountRecord{}
	for _, record := range records {
		if _, exists := byType[record.Type]; exists || record.UserAccountId != account.ID || record.TenantId != account.TenantId {
			return false, errors.New("任务账户流水冲突，请人工核账")
		}
		byType[record.Type] = record
	}
	pre, prepaid := byType[biztype.UserAccountRecordTypePreDeduct]
	returned, refunded := byType[biztype.UserAccountRecordTypeReturnPreDeduct]
	consumed, settled := byType[biztype.UserAccountRecordTypeDeductFrozen]
	matches := func(value, expected float64) bool { return math.Abs(value-expected) < 0.000001 }
	if prepaid && !matches(pre.Amount, -amount) {
		return false, errors.New("任务预扣金额与请求不一致")
	}
	cancelMarker := fmt.Sprintf("[%s_cancel:%.2f] ", bizType, amount)
	if refunded && !matches(returned.Amount, amount) && !(returned.Amount == 0 && !prepaid && strings.HasPrefix(returned.Remarks, cancelMarker)) {
		return false, errors.New("任务退款金额与请求不一致")
	}
	if refunded && !prepaid && returned.Amount != 0 {
		return false, errors.New("任务退款缺少原预扣流水，请人工核账")
	}
	if settled && (!prepaid || !matches(consumed.Amount, -amount)) {
		return false, errors.New("任务结算流水与预扣不一致")
	}
	if refunded && settled {
		return false, errors.New("任务退款和结算流水冲突，请人工核账")
	}
	switch operation {
	case biztype.UserAccountRecordTypePreDeduct:
		if refunded || settled {
			return false, errors.New("任务已取消、退款或结算，不得重新预扣")
		}
		return prepaid, nil
	case biztype.UserAccountRecordTypeDeductFrozen:
		if refunded {
			return false, errors.New("任务已取消或退款，不得结算")
		}
		if !prepaid {
			return false, errors.New("任务尚未预扣，不得结算")
		}
		return settled, nil
	case biztype.UserAccountRecordTypeReturnPreDeduct:
		if settled {
			return false, errors.New("任务已结算，不得退回预扣")
		}
		if refunded {
			return true, nil
		}
		if !prepaid {
			cancelRemarks := []rune(cancelMarker + remarks)
			if len(cancelRemarks) > 128 {
				cancelRemarks = cancelRemarks[:128]
			}
			err := tx.Create(&models.UserAccountRecord{
				UserId: uint(userID), UserAccountId: account.ID, TenantId: account.TenantId,
				RecordOn: idgen.GenerateUserAccountRecordNo(), Subject: subject,
				BeforeBalance: account.Balance, Amount: 0, AfterBalance: account.Balance,
				BizType: bizType, BizId: bizID, Type: operation,
				StatusText: "取消未执行的任务预扣", Remarks: string(cancelRemarks),
			}).Error
			return true, err
		}
		return false, nil
	}
	return false, errors.New("任务账户操作不正确")
}

func (u *UserAccountLogic) userAccountOperationExists(ctx context.Context, userId uint64, bizType, bizId string, recordType biztype.UserAccountRecordType) (bool, error) {
	var count int64
	if err := fit.HandleGormQueryError(u.svcCtx.DB.WithContext(ctx).Model(&models.UserAccountRecord{}).
		Where("user_id = ? AND biz_type = ? AND biz_id = ? AND type = ?", userId, bizType, bizId, recordType).
		Count(&count).Error); err != nil {
		return false, err
	}
	return count > 0, nil
}
