package admlogic

import (
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantAccountLogic struct {
	DB *gorm.DB
}

func (l *TenantAccountLogic) TenantAccountList(request admreq.QueryTenantAccountListRequest) (any, error) {
	tx := l.DB.Table(fmt.Sprintf("%s AS tenant_account", dbtable.MySQL(new(models.TenantAccount).TableName()))).
		Joins(fmt.Sprintf("LEFT JOIN %s AS tenant ON tenant.tenant_id = tenant_account.tenant_id", dbtable.MySQL(new(models.Tenant).TableName())))

	if request.TenantId != "" {
		tx = tx.Where("tenant_account.tenant_id = ?", request.TenantId)
	}
	if request.TenantName != "" {
		tx = tx.Where("tenant.tenant_name LIKE ?", "%"+request.TenantName+"%")
	}

	var total int64
	if !request.NoTotal {
		tx.Count(&total)
	}

	var rows []map[string]any
	if err := fit.HandleGormQueryError(
		tx.Select("tenant_account.id, tenant_account.tenant_id, tenant.tenant_name, tenant.status as tenant_status, tenant_account.balance, tenant_account.withdraw_amount, tenant_account.total_recharge, tenant_account.total_consume, tenant_account.total_withdraw, tenant_account.created_at").
			Order("tenant_account.created_at DESC").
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

// UpdateTenantBalance 修改租户算力（增加/减少）
func (l *TenantAccountLogic) UpdateTenantBalance(operatorId uint, request admreq.UpdateTenantBalanceRequest) (any, error) {
	var account models.TenantAccount
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id, tenant_id, balance, total_recharge, total_consume, version").Take(&account, "tenant_id = ?", request.TenantId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账户不存在")
	}

	recordType := request.Type
	var amount float64
	var subject string

	switch recordType {
	case biztype.TenantRecordBalanceInc:
		amount = request.Amount
		subject = "增加算力"
	case biztype.TenantRecordBalanceDec:
		amount = -request.Amount
		subject = "减少算力"
		if account.Balance < request.Amount {
			return fres.ClientErrResp(fres.StatusClientErr, "算力不足")
		}
	}

	beforeBalance := account.Balance
	afterBalance := beforeBalance + amount

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&account).Where("version = ?", account.Version).Updates(map[string]interface{}{
			"balance": afterBalance,
			"version": account.Version + 1,
		})
		if result.Error != nil {
			flog.Error("", zap.Error(result.Error))
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("操作冲突，请重试")
		}

		if recordType == biztype.TenantRecordBalanceInc {
			if err = tx.Model(&account).Update("total_recharge", gorm.Expr("total_recharge + ?", request.Amount)).Error; err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		err = tx.Create(&models.TenantAccountRecord{
			TenantId:      request.TenantId,
			TenantAccount: account.ID,
			RecordOn:      idgen.GenerateTenantAccountRecordNo(),
			OperatorId:    operatorId,
			OperatorRole:  string(biztype.TenantOperatorMaster),
			AccountType:   string(biztype.TenantAccountTypeBalance),
			Type:          recordType,
			Subject:       subject,
			BeforeBalance: beforeBalance,
			Amount:        amount,
			AfterBalance:  afterBalance,
			StatusText:    "成功",
			Remarks:       request.Remarks,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		if err.Error() == "操作冲突，请重试" {
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
