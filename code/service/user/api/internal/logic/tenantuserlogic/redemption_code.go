package tenantuserlogic

import (
	"fmt"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantuserreq"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type RedemptionCodeLogic struct {
	DB       *gorm.DB
	TenantId string
	UserId   uint
}

// ExchangeRedemptionCode 兑换卡密（用户）
func (l *RedemptionCodeLogic) ExchangeRedemptionCode(req tenantuserreq.ExchangeRedemptionCodeRequest) (any, error) {
	var code models.RedemptionCode
	codeTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, tenant_id, code, amount, status").Scopes(scopes.WithTenant(l.TenantId)).Take(&code, "code = ?", req.Code))
	if err != nil {
		flog.Error("查询卡密失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if codeTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "卡密不存在")
	}

	if code.Status != 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "卡密已使用或已作废")
	}

	if code.TenantId != l.TenantId {
		return fres.ClientErrResp(fres.StatusClientErr, "卡密不属于当前站点")
	}

	var ua models.UserAccount
	uaTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id, user_id, balance, income, version").Take(&ua, "user_id = ?", l.UserId))
	if err != nil {
		flog.Error("查询用户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if uaTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户账户不存在")
	}

	var ta models.TenantAccount
	taTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, tenant_id, freeze_amount, version").Take(&ta, "tenant_id = ?", l.TenantId))
	if err != nil {
		flog.Error("查询租户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if taTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户账户不存在")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.RedemptionCode{}).Where("id = ? AND status = 0", code.ID).Updates(map[string]interface{}{
			"status":            1,
			"exchanged_user_id": l.UserId,
			"exchanged_at":      time.Now(),
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("卡密已被使用或作废")
		}

		result = tx.Model(&models.TenantAccount{}).Where("id = ? AND version = ? AND freeze_amount >= ?", ta.ID, ta.Version, code.Amount).Updates(map[string]interface{}{
			"freeze_amount": gorm.Expr("freeze_amount - ?", code.Amount),
			"version":       ta.Version + 1,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		result = tx.Model(&models.UserAccount{}).Where("id = ? AND version = ?", ua.ID, ua.Version).Updates(map[string]interface{}{
			"balance": ua.Balance + code.Amount,
			"income":  gorm.Expr("income + ?", code.Amount),
			"version": ua.Version + 1,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		if err = tx.Create(&models.UserAccountRecord{
			UserId:        l.UserId,
			UserAccountId: ua.ID,
			TenantId:      l.TenantId,
			RecordOn:      idgen.GenerateUserAccountRecordNo(),
			Subject:       "卡密兑换",
			BeforeBalance: ua.Balance,
			Amount:        code.Amount,
			AfterBalance:  ua.Balance + code.Amount,
			BizType:       "redemption_code",
			BizId:         code.Code,
			Type:          biztype.UserAccountRecordTypeRecharge,
			StatusText:    "成功",
		}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("兑换卡密事务失败", zap.Error(err))
		if err.Error() == "操作冲突，请重试" || err.Error() == "卡密已被使用或作废" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "兑换失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "兑换成功",
		Result: fit.H{"amount": code.Amount},
	}, nil
}
