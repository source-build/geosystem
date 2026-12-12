package tenantlogic

import (
	"fmt"
	"math"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type RedemptionCodeLogic struct {
	DB       *gorm.DB
	TenantId string
}

// CreateRedemptionCode 生成卡密
func (l *RedemptionCodeLogic) CreateRedemptionCode(operatorId uint, req tenantreq.CreateRedemptionCodeRequest) (any, error) {
	cents := math.Round(req.Amount * 100)
	if cents < 1 || cents > 9_999_999_999 || math.IsNaN(cents) || math.Abs(req.Amount*100-cents) > 0.000001 {
		return fres.ClientErrResp(fres.StatusClientErr, "卡密面额无效，最多保留两位小数")
	}
	req.Amount = cents / 100
	totalAmount := cents * float64(req.Quantity) / 100

	var ta models.TenantAccount
	taTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, tenant_id, balance, freeze_amount, version").Take(&ta, "tenant_id = ?", l.TenantId))
	if err != nil {
		flog.Error("查询租户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if taTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户账户不存在")
	}

	if ta.Balance < totalAmount {
		return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
	}

	codes := make([]models.RedemptionCode, 0, req.Quantity)
	for i := 0; i < req.Quantity; i++ {
		codes = append(codes, models.RedemptionCode{
			TenantId:      l.TenantId,
			CreatorUserId: operatorId,
			Code:          uuidutil.GenerateShort22(),
			Amount:        req.Amount,
			Status:        0,
			Remark:        req.Remark,
		})
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.TenantAccount{}).Where("id = ? AND version = ?", ta.ID, ta.Version).Updates(map[string]interface{}{
			"balance":       ta.Balance - totalAmount,
			"freeze_amount": gorm.Expr("freeze_amount + ?", totalAmount),
			"version":       ta.Version + 1,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		if err = tx.Create(&codes).Error; err != nil {
			return err
		}

		if err = tx.Create(&models.TenantAccountRecord{
			TenantId:      l.TenantId,
			TenantAccount: ta.ID,
			RecordOn:      idgen.GenerateTenantAccountRecordNo(),
			OperatorId:    operatorId,
			OperatorRole:  string(biztype.TenantOperatorSelf),
			AccountType:   string(biztype.TenantAccountTypeBalance),
			Type:          biztype.TenantRecordCardFreeze,
			Subject:       fmt.Sprintf("生成卡密%d张", req.Quantity),
			BeforeBalance: ta.Balance,
			Amount:        -totalAmount,
			AfterBalance:  ta.Balance - totalAmount,
			BizType:       "redemption_code",
			StatusText:    "成功",
			Remarks:       req.Remark,
		}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("生成卡密事务失败", zap.Error(err))
		if err.Error() == "操作冲突，请重试" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "生成失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "生成成功",
	}, nil
}

// RedemptionCodeList 查询卡密列表（连表生成者+兑换者头像昵称）
func (l *RedemptionCodeLogic) RedemptionCodeList(req tenantreq.QueryRedemptionCodeListRequest) (any, error) {
	rcTable := dbtable.MySQL(models.RedemptionCode{}.TableName())
	userTable := dbtable.MySQL(new(models.User{}).TableName())
	selectFields := "rc.*, cu.nick_name AS creator_nick_name, cu.avatar AS creator_avatar, eu.nick_name AS exchanged_nick_name, eu.avatar AS exchanged_avatar"

	buildQuery := func() *gorm.DB {
		q := l.DB.Table(fmt.Sprintf("%s AS rc", rcTable)).
			Joins(fmt.Sprintf("LEFT JOIN %s AS cu ON cu.id = rc.creator_user_id", userTable)).
			Joins(fmt.Sprintf("LEFT JOIN %s AS eu ON eu.id = rc.exchanged_user_id", userTable)).
			Where("rc.tenant_id = ? AND rc.deleted_at IS NULL", l.TenantId)
		if req.Status != nil {
			q = q.Where("rc.status = ?", *req.Status)
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count redemption_code failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []map[string]interface{}
	if err := fit.HandleGormQueryError(buildQuery().Select(selectFields).Order("rc.id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query redemption_code list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if rows == nil {
		rows = []map[string]interface{}{}
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: fit.H{"total": total, "rows": rows},
	}, nil
}

// CancelRedemptionCode 作废卡密（租户，仅未使用可作废）
func (l *RedemptionCodeLogic) CancelRedemptionCode(operatorId uint, id uint) (any, error) {
	var code models.RedemptionCode
	codeTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, tenant_id, amount, status").Scopes(scopes.WithTenant(l.TenantId)).Take(&code, id))
	if err != nil {
		flog.Error("查询卡密失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if codeTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "卡密不存在")
	}
	if code.Status != 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "仅未使用的卡密可作废")
	}

	var ta models.TenantAccount
	taTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, tenant_id, balance, freeze_amount, version").Take(&ta, "tenant_id = ?", l.TenantId))
	if err != nil {
		flog.Error("查询租户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if taTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户账户不存在")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.RedemptionCode{}).Where("id = ? AND status = 0", id).Update("status", 2)
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return fmt.Errorf("卡密状态已变更，请重试")
		}

		result = tx.Model(&models.TenantAccount{}).Where("id = ? AND version = ? AND freeze_amount >= ?", ta.ID, ta.Version, code.Amount).Updates(map[string]interface{}{
			"freeze_amount": gorm.Expr("freeze_amount - ?", code.Amount),
			"balance":       gorm.Expr("balance + ?", code.Amount),
			"version":       ta.Version + 1,
		})
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		if err = tx.Create(&models.TenantAccountRecord{
			TenantId:      l.TenantId,
			TenantAccount: ta.ID,
			RecordOn:      idgen.GenerateTenantAccountRecordNo(),
			OperatorId:    operatorId,
			OperatorRole:  string(biztype.TenantOperatorSelf),
			AccountType:   string(biztype.TenantAccountTypeBalance),
			Type:          biztype.TenantRecordCardUnfreeze,
			Subject:       "作废卡密退回",
			BeforeBalance: ta.Balance,
			Amount:        code.Amount,
			AfterBalance:  ta.Balance + code.Amount,
			BizType:       "redemption_code",
			BizId:         fmt.Sprintf("%d", id),
			StatusText:    "成功",
		}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("作废卡密事务失败", zap.Error(err))
		if err.Error() == "操作冲突，请重试" || err.Error() == "卡密状态已变更，请重试" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "作废失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "作废成功",
	}, nil
}
