package tenantlogic

import (
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantUserAccountLogic struct {
	DB       *gorm.DB
	TenantId string
}

// TenantUserAccountList 查询租户用户账户列表（联查用户基本信息）
func (l *TenantUserAccountLogic) TenantUserAccountList(req tenantreq.QueryTenantUserAccountListRequest) (any, error) {
	var rows []map[string]interface{}
	userAccountTable := dbtable.MySQL(models.UserAccount{}.TableName())
	userTable := dbtable.MySQL(new(models.User).TableName())

	db := l.DB.
		Table(fmt.Sprintf("%s AS acc", userAccountTable)).
		Select(`acc.id, acc.user_id, acc.income, acc.outcome, acc.balance, acc.freeze_amount, acc.withdraw_amount, acc.created_at,
			u.nick_name, u.avatar, u.status, u.platform_id
		`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS u ON u.id = acc.user_id", userTable)).
		Where("acc.tenant_id = ? AND u.platform_id LIKE ?", l.TenantId, "3%").
		Order("acc.created_at DESC")

	if req.NickName != "" {
		db.Where("u.nick_name LIKE ?", "%"+req.NickName+"%")
	}

	var total int64
	err := fit.HandleGormQueryError(db.Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取用户账户列表失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: map[string]interface{}{
			"rows":  rows,
			"total": total,
		},
	}, nil
}

// TenantUserAccountRecordList 查询租户用户账户流水列表
func (l *TenantUserAccountLogic) TenantUserAccountRecordList(req tenantreq.QueryTenantUserAccountRecordListRequest) (any, error) {
	var rows []map[string]interface{}
	recordTable := dbtable.MySQL(models.UserAccountRecord{}.TableName())

	db := l.DB.
		Table(fmt.Sprintf("%s AS r", recordTable)).
		Select(`r.id, r.user_id, r.user_account_id, r.record_on, r.distributed_id, r.subject,
			r.before_balance, r.amount, r.after_balance, r.biz_type, r.biz_id, r.type, r.status_text, r.remarks, r.created_at
		`).
		Where("r.tenant_id = ? AND r.user_id = ?", l.TenantId, req.UserId).
		Order("r.created_at DESC")

	if req.BizType != "" {
		db.Where("r.biz_type = ?", req.BizType)
	}
	if req.Type != "" {
		db.Where("r.type = ?", req.Type)
	}

	var total int64
	err := fit.HandleGormQueryError(db.Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取账户流水列表失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: map[string]interface{}{
			"rows":  rows,
			"total": total,
		},
	}, nil
}

// RechargeTenantUserAccount 租户给用户账户充值
func (l *TenantUserAccountLogic) RechargeTenantUserAccount(operatorId uint, req tenantreq.RechargeTenantUserAccountRequest) (any, error) {
	var tenantAccount models.TenantAccount
	taTx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Select("id, tenant_id, balance, total_consume, version").Take(&tenantAccount, "tenant_id = ?", l.TenantId),
	)
	if err != nil {
		flog.Error("查询租户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if taTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户账户不存在")
	}

	if tenantAccount.Balance < req.Amount {
		return fres.ClientErrResp(fres.StatusClientErr, "你的账户算力不足")
	}

	var userAccount models.UserAccount
	uaTx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id, user_id, balance, income, version").Take(&userAccount, "user_id = ?", req.UserId),
	)
	if err != nil {
		flog.Error("查询用户账户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if uaTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户账户不存在")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.TenantAccount{}).Where("id = ? AND version = ?", tenantAccount.ID, tenantAccount.Version).Updates(map[string]interface{}{
			"balance":       tenantAccount.Balance - req.Amount,
			"total_consume": gorm.Expr("total_consume + ?", req.Amount),
			"version":       tenantAccount.Version + 1,
		})
		if result.Error != nil {
			flog.Error("更新租户账户失败", zap.Error(result.Error))
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		result = tx.Model(&models.UserAccount{}).Where("id = ? AND version = ?", userAccount.ID, userAccount.Version).Updates(map[string]interface{}{
			"balance": userAccount.Balance + req.Amount,
			"income":  gorm.Expr("income + ?", req.Amount),
			"version": userAccount.Version + 1,
		})
		if result.Error != nil {
			flog.Error("更新用户账户失败", zap.Error(result.Error))
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		if err := tx.Create(&models.TenantAccountRecord{
			TenantId:      l.TenantId,
			TenantAccount: tenantAccount.ID,
			RecordOn:      idgen.GenerateTenantAccountRecordNo(),
			OperatorId:    operatorId,
			OperatorRole:  string(biztype.TenantOperatorSelf),
			AccountType:   string(biztype.TenantAccountTypeBalance),
			Type:          biztype.TenantRecordAllocate,
			Subject:       "给用户充值",
			BeforeBalance: tenantAccount.Balance,
			Amount:        -req.Amount,
			AfterBalance:  tenantAccount.Balance - req.Amount,
			BizType:       "user_recharge",
			BizId:         fmt.Sprintf("%d", req.UserId),
			StatusText:    "成功",
			Remarks:       req.Remarks,
		}).Error; err != nil {
			flog.Error("创建租户流水记录失败", zap.Error(err))
			return err
		}

		if err := tx.Create(&models.UserAccountRecord{
			UserId:        req.UserId,
			UserAccountId: userAccount.ID,
			TenantId:      l.TenantId,
			RecordOn:      idgen.GenerateUserAccountRecordNo(),
			Subject:       "站点充值",
			BeforeBalance: userAccount.Balance,
			Amount:        req.Amount,
			AfterBalance:  userAccount.Balance + req.Amount,
			BizType:       "user_recharge",
			BizId:         l.TenantId,
			Type:          biztype.UserAccountRecordTypeRecharge,
			StatusText:    "成功",
			Remarks:       req.Remarks,
		}).Error; err != nil {
			flog.Error("创建用户流水记录失败", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("充值事务失败", zap.Error(err))
		if err.Error() == "操作冲突，请重试" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "充值失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "充值成功",
	}, nil
}
