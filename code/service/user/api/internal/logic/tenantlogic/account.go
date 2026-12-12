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
	"sourcebuild.cn/code/microservices/user/models"
)

type AccountLogic struct {
	DB       *gorm.DB
	TenantId string
}

// AccountInfo 查询租户账户信息
func (l *AccountLogic) AccountInfo() (any, error) {
	var account models.TenantAccount
	tx, err := fit.HandleGormQueryErrorFromTx(
		l.DB.Scopes(scopes.WithTenant(l.TenantId)).
			Select("balance, total_recharge, total_consume, total_withdraw, withdraw_amount").
			Take(&account),
	)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账户不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: account,
	}, nil
}

// AccountRecordList 查询租户账户流水记录
func (l *AccountLogic) AccountRecordList(request tenantreq.AccountRecordListRequest) (any, error) {
	tx := l.DB.Table(fmt.Sprintf("%s AS r", dbtable.MySQL(new(models.TenantAccountRecord).TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS u ON u.id = r.operator_id", dbtable.MySQL(new(models.User).TableName()))).
		Where("r.tenant_id = ?", l.TenantId)

	if request.AccountType != "" {
		tx = tx.Where("r.account_type = ?", request.AccountType)
	}
	if request.Type != "" {
		tx = tx.Where("r.type = ?", request.Type)
	}
	if request.BizType != "" {
		tx = tx.Where("r.biz_type = ?", request.BizType)
	}

	var total int64
	if !request.NoTotal {
		tx.Count(&total)
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(
		tx.Select("r.id, r.record_on, r.operator_id, r.operator_role, u.nick_name AS operator_name, r.account_type, r.type, r.subject, r.before_balance, r.amount, r.after_balance, r.biz_type, r.biz_id, r.target_tenant_id, r.status_text, r.remarks, r.created_at").
			Order("r.created_at DESC").
			Offset(request.Offset()).Limit(request.PageSize).
			Find(&rows).Error,
	); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"rows":  rows,
			"total": total,
		},
	}, nil
}
