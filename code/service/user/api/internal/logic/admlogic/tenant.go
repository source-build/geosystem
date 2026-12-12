package admlogic

import (
	"context"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
	"sourcebuild.cn/code/microservices/user/api/internal/utils"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/bizrole"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantLogic struct {
	DB  *gorm.DB
	Svc *svc.ServiceContext
}

func (l *TenantLogic) AddTenant(request admreq.CommonTenantRequest) (any, error) {
	var expireTime *time.Time
	if request.ExpireTime != "" {
		t := carbon.Parse(request.ExpireTime)
		if carbon.Now().Gte(t) {
			return fres.ClientErrResp(fres.StatusClientErr, "到期时间不能早于当前时间")
		}
		expireTime = utils.TimePtr(t.StdTime())

		if t.Lt(carbon.Now().AddHour()) {
			return fres.ClientErrResp(fres.StatusClientErr, "到期时间不能早于当前时间1小时")
		}
	}

	var tenantModel models.Tenant
	count, err := sqlutil.Count(l.DB.Unscoped().Model(&tenantModel).Where("tenant_id = ?", request.TenantId), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户信息失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户ID已存在")
	}

	count, err = sqlutil.Count(l.DB.Model(&tenantModel).Where("tenant_name = ?", request.TenantName), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户信息失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户名称已存在")
	}

	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	defer authConn.Close()

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		user := models.User{
			NickName:   request.TenantName,
			PlatformID: idgen.GenerateAdminUserPlatformID(),
			Roles:      bizrole.TenantAdmin,
			TenantId:   request.TenantId,
			Status:     0,
			LastLogin:  nil,
		}
		err = tx.Create(&user).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		tenant := models.Tenant{
			UserId:          user.ID,
			TenantId:        request.TenantId,
			TenantName:      request.TenantName,
			ContactUserName: request.ContactUserName,
			ContactPhone:    request.ContactPhone,
			CompanyName:     request.CompanyName,
			LicenseNumber:   request.LicenseNumber,
			Address:         request.Address,
			AccountCount:    request.AccountCount,
			Domain:          request.Domain,
			Remark:          request.Remark,
			Status:          request.Status,
			ExpireTime:      expireTime,
		}
		err = tx.Create(&tenant).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		pass, _ := fit.PasswordHash(request.AdminPassword)
		err = tx.Create(&models.UserAuth{
			Identifier:   request.AdminUserName,
			Credential:   pass,
			UserID:       user.ID,
			IdentityType: biztype.UserIdentityTypeTenant,
			TenantId:     tenant.TenantId,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Create(&models.TenantAccount{
			UserId:   user.ID,
			TenantId: tenant.TenantId,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Create(&models.TenantPricing{
			UserId:                   user.ID,
			TenantId:                 tenant.TenantId,
			SeoDiagnoseTaskPrice:     viper.GetFloat64("pricing.seo_diagnose_task_price"),
			SpecialDiagnoseTaskPrice: viper.GetFloat64("pricing.special_diagnose_task_price"),
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if expireTime != nil {
			err = l.Svc.Redis.HSet(context.Background(), rediskeys.NewUserLogin().TenantInfo(tenant.TenantId), "ex", expireTime.Unix()).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		_, err = authenticationpb.NewRoutePermissionClient(authConn).DistributeRole(context.Background(), &authenticationpb.DistributeRoleRequest{
			Sub:  strconv.Itoa(int(user.ID)),
			Role: bizrole.TenantAdmin,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "创建租户失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditTenant 编辑租户
func (l *TenantLogic) EditTenant(tenantId string, request admreq.CommonTenantRequest) (any, error) {
	var expireTime *time.Time
	if request.ExpireTime != "" {
		t := carbon.Parse(request.ExpireTime)
		if carbon.Now().Gte(t) {
			return fres.ClientErrResp(fres.StatusClientErr, "到期时间不能早于当前时间")
		}

		if t.Lt(carbon.Now().AddHour()) {
			return fres.ClientErrResp(fres.StatusClientErr, "到期时间不能早于当前时间1小时")
		}

		expireTime = utils.TimePtr(t.StdTime())
	}

	if tenantId == "000000" {
		return fres.ClientErrResp(fres.StatusClientErr, "不允许操作总租户")
	}

	var tenant models.Tenant
	db := l.DB.Select("id, tenant_id,user_id").Take(&tenant, "tenant_id = ?", tenantId)
	tx, err := fit.HandleGormQueryErrorFromTx(db)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户信息失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户不存在")
	}

	count, err := sqlutil.Count(l.DB.Model(&tenant).Where("tenant_name = ? AND tenant_id != ?", request.TenantName, tenantId), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户信息失败")
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户名称已存在")
	}

	upMap := map[string]interface{}{
		"tenant_name":       request.TenantName,
		"contact_user_name": request.ContactUserName,
		"contact_phone":     request.ContactPhone,
		"company_name":      request.CompanyName,
		"license_number":    request.LicenseNumber,
		"address":           request.Address,
		"account_count":     request.AccountCount,
		"domain":            request.Domain,
		"remark":            request.Remark,
		"status":            request.Status,
	}
	if expireTime != nil {
		upMap["expire_time"] = expireTime
	} else {
		upMap["expire_time"] = nil
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Scopes(scopes.WithTenant(tenant.TenantId)).Model(&tenant).Updates(upMap).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if expireTime != nil {
			err = l.Svc.Redis.HSet(context.Background(), rediskeys.NewUserLogin().TenantInfo(tenant.TenantId), "ex", expireTime.Unix()).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		} else {
			err = l.Svc.Redis.HDel(context.Background(), rediskeys.NewUserLogin().TenantInfo(tenant.TenantId), "ex").Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		if request.Status == 1 || request.Status == 2 {
			ul := rediskeys.NewUserLogin()
			keys := []string{
				ul.UserLoginInfo(tenant.GetUserId(), biztype.UserEnvTypeTypeWeb),
				ul.UserLoginAuth(tenant.GetUserId(), biztype.UserEnvTypeTypeWeb),
			}
			err = l.Svc.Redis.Del(context.Background(), keys...).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "更新租户信息失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelTenant 删除租户
func (l *TenantLogic) DelTenant(tenantId string) (any, error) {
	if tenantId == "000000" {
		return fres.ClientErrResp(fres.StatusClientErr, "不允许删除总租户")
	}

	var tenant models.Tenant
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id,status").Take(&tenant, "tenant_id = ?", tenantId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户详情失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户不存在")
	}

	if tenant.Status == 3 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户已注销,无法删除")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Model(&models.Tenant{}).Where("tenant_id = ?", tenantId).Update("status", 3).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Delete(&tenant).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Model(&models.User{}).Where("id = ?", tenant.UserId).Update("status", 2).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Where("id = ?", tenant.UserId).Delete(&models.User{}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Where("user_id = ?", tenant.UserId).Delete(&models.UserSetting{}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = l.Svc.Redis.Del(context.Background(), rediskeys.NewUS().Key(tenant.UserId)).Err(); err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Where("user_id = ?", tenant.UserId).Delete(&models.UserAccount{}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = tx.Where("tenant_id = ?", tenantId).Delete(&models.TenantPricing{}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		ul := rediskeys.NewUserLogin()
		keys := []string{
			ul.UserLoginInfo(tenant.GetUserId(), biztype.UserEnvTypeTypeWeb),
			ul.UserLoginAuth(tenant.GetUserId(), biztype.UserEnvTypeTypeWeb),
		}
		err = l.Svc.Redis.Del(context.Background(), keys...).Err()
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		err = l.Svc.Redis.HSet(context.Background(), ul.TenantInfo(tenantId), "ex", time.Now().Unix()).Err()
		if err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "删除租户失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditTenantStatus 租户状态切换
func (l *TenantLogic) EditTenantStatus(tenantId string, value int) (any, error) {
	var tenant models.Tenant
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id,status,expire_time").Take(&tenant, "tenant_id = ?", tenantId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户详情失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户不存在")
	}

	if int(tenant.Status) == value {
		return fres.ClientErrResp(fres.StatusClientErr, "状态未改变")
	}

	if value == 0 {
		err = tx.Model(&tenant).Update("status", value).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "更新租户状态失败")
		}

		err = l.DB.Transaction(func(tx *gorm.DB) error {
			err = tx.Model(&tenant).Update("status", 0).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			err = tx.Model(&models.User{}).Where("id = ?", tenant.UserId).Update("status", 0).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			if tenant.ExpireTime != nil {
				err = l.Svc.Redis.HSet(context.Background(), rediskeys.NewUserLogin().TenantInfo(tenantId), "ex", tenant.ExpireTime.Unix()).Err()
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}
			} else {
				err = l.Svc.Redis.HDel(context.Background(), rediskeys.NewUserLogin().TenantInfo(tenantId), "ex").Err()
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}
			}

			return nil
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	if value == 1 {
		err = l.DB.Transaction(func(tx *gorm.DB) error {
			err = tx.Model(&tenant).Update("status", 1).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			err = tx.Model(&models.User{}).Where("id = ?", tenant.UserId).Update("status", 1).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			ul := rediskeys.NewUserLogin()
			keys := []string{
				ul.UserLoginInfo(tenant.GetUserId(), biztype.UserEnvTypeTypeWeb),
				ul.UserLoginAuth(tenant.GetUserId(), biztype.UserEnvTypeTypeWeb),
			}
			err = l.Svc.Redis.Del(context.Background(), keys...).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			err = l.Svc.Redis.HSet(context.Background(), rediskeys.NewUserLogin().TenantInfo(tenantId), "ex", time.Now().Unix()).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			return nil
		})
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// TenantList 租户列表
func (l *TenantLogic) TenantList(request admreq.QueryTenantListRequest) (any, error) {
	var rows []map[string]interface{}
	authTable := dbtable.MySQL(models.UserAuth{}.TableName())
	db := l.DB.Table(dbtable.MySQL(models.Tenant{}.TableName()) + " AS t")
	if request.TenantId != "" {
		db = db.Where("t.tenant_id = ?", request.TenantId)
	}
	if request.TenantName != "" {
		db = db.Where("t.tenant_name LIKE ?", "%"+request.TenantName+"%")
	}
	if request.ContactUserName != "" {
		db = db.Where("t.contact_user_name LIKE ?", "%"+request.ContactUserName+"%")
	}
	if request.ContactPhone != "" {
		db = db.Where("t.contact_phone LIKE ?", "%"+request.ContactPhone+"%")
	}
	if request.CompanyName != "" {
		db = db.Where("t.company_name LIKE ?", "%"+request.CompanyName+"%")
	}

	var total int64
	sql := db.Select("t.id, t.user_id, t.tenant_id, t.tenant_name, t.contact_user_name, t.contact_phone, t.company_name, t.address, t.account_count, t.domain, t.remark, t.status, t.expire_time, t.created_at, (SELECT JSON_ARRAYAGG(JSON_OBJECT('identity_type', identity_type, 'identifier', identifier)) FROM " + authTable + " WHERE user_id = t.user_id) as auths").
		Order("created_at DESC").
		Offset(request.Offset()).
		Limit(request.PageSize).
		Find(&rows).Offset(-1).Limit(-1).Count(&total)
	err := fit.HandleGormQueryError(sql.Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户列表失败")
	}

	return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
			Result: map[string]interface{}{
				"rows":  rows,
				"total": total,
			},
		},
		nil
}

// TenantDetail 租户详情
func (l *TenantLogic) TenantDetail(tenantId string) (any, error) {
	var tenant models.Tenant
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(tenantId)).Take(&tenant))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户详情失败")
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户不存在")
	}

	var adminAccounts map[string]interface{}
	err = fit.HandleGormQueryError(l.DB.Model(&models.UserAuth{}).Select("identifier").Where("user_id = ? AND identity_type = ?", tenant.UserId, biztype.UserIdentityTypeTenant).Take(&adminAccounts).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取管理员绑定的账号失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"tenant":         tenant,
			"admin_accounts": adminAccounts,
		},
	}, nil
}

// TenantOptions 租户选项列表（用于前端下拉选择）
func (l *TenantLogic) TenantOptions() (any, error) {
	var options []map[string]interface{}
	tx := l.DB.Model(&models.Tenant{}).
		Select("tenant_id as id, tenant_name as name").
		Where("status != 3").
		Order("created_at DESC").
		Find(&options)
	err := fit.HandleGormQueryError(tx.Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取租户选项失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: options,
	}, nil
}
