package tenantlogic

import (
	"context"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/scopes"
)

type AccountPasswordLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	Ctx      context.Context
	TenantId string
	UserId   uint
}

// CreateAccountPassword 新增账号密码
func (l *AccountPasswordLogic) CreateAccountPassword(req tenantreq.CreateAccountPasswordRequest) (any, error) {
	ap := models.AccountPassword{
		TenantID: l.TenantId,
		UserID:   l.UserId,
		SiteName: req.SiteName,
		SiteURL:  req.SiteURL,
		Account:  req.Account,
		Password: req.Password,
		Nickname: req.Nickname,
	}
	if err := l.PG.Create(&ap).Error; err != nil {
		flog.Error("create account_password failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "新增失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "新增成功",
		Result: ap,
	}, nil
}

// EditAccountPassword 编辑账号密码
func (l *AccountPasswordLogic) EditAccountPassword(id uint, req tenantreq.EditAccountPasswordRequest) (any, error) {
	result := l.PG.Model(&models.AccountPassword{}).Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).Updates(map[string]interface{}{
		"site_name": req.SiteName,
		"site_url":  req.SiteURL,
		"account":   req.Account,
		"password":  req.Password,
		"nickname":  req.Nickname,
	})
	if result.Error != nil {
		flog.Error("update account_password failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "编辑失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "编辑成功",
	}, nil
}

// DeleteAccountPassword 删除账号密码
func (l *AccountPasswordLogic) DeleteAccountPassword(id uint) (any, error) {
	result := l.PG.Scopes(scopes.WithTenant(l.TenantId)).Unscoped().Where("id = ?", id).Delete(&models.AccountPassword{})
	if result.Error != nil {
		flog.Error("delete account_password failed", zap.Error(result.Error))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除失败")
	}
	if result.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号不存在")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "删除成功",
	}, nil
}

// GetAccountPassword 查询账号密码详情
func (l *AccountPasswordLogic) GetAccountPassword(id uint) (any, error) {
	var ap models.AccountPassword
	tx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Where("id = ?", id).First(&ap))
	if err != nil {
		flog.Error("query account_password failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号不存在")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: ap,
	}, nil
}

// AccountPasswordList 查询账号密码列表
func (l *AccountPasswordLogic) AccountPasswordList(req tenantreq.QueryAccountPasswordListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.AccountPassword{}).Scopes(scopes.WithTenant(l.TenantId))
		if req.SiteName != "" {
			q = q.Where("site_name ILIKE ?", "%"+req.SiteName+"%")
		}
		if req.Account != "" {
			q = q.Where("account ILIKE ?", "%"+req.Account+"%")
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count account_password failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []models.AccountPassword
	if err := fit.HandleGormQueryError(buildQuery().Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query account_password list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}
