package tenantlogic

import (
	"context"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/loginlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantUserLogic struct {
	DB       *gorm.DB
	Ctx      context.Context
	TenantId string
	Svc      *svc.ServiceContext
}

// CreateTenantUser 创建用户
func (l *TenantUserLogic) CreateTenantUser(req tenantreq.CreateTenantUserRequest) (any, error) {
	if req.Exp > 0 && req.Exp <= time.Now().Unix() {
		return fres.ClientErrResp(fres.StatusClientErr, "过期时间不能小于当前时间")
	}

	count, err := sqlutil.Count(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Model(&models.UserAuth{}).Where("identifier = ? AND identity_type = ?", req.Account, biztype.UserIdentityTypeTenant), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("账号 %s 已存在", req.Account))
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		nickName := req.NickName
		if nickName == "" {
			nickName = "用户_" + fit.NewRandom().PureDigital(7)
		}

		pass, _ := fit.PasswordHash(req.InitPassword)
		user := models.User{
			NickName:   nickName,
			PlatformID: idgen.GenerateTenantUserPlatformID(),
			TenantId:   l.TenantId,
			Status:     0,
		}
		if req.Exp > 0 {
			user.Exp = req.Exp
		}
		if err = tx.Create(&user).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Create(&models.UserAuth{
			Credential:   pass,
			Identifier:   req.Account,
			UserID:       user.ID,
			TenantId:     l.TenantId,
			IdentityType: biztype.UserIdentityTypeTenant,
		}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Create(&models.UserAccount{UserId: user.ID, TenantId: l.TenantId, MinWithdrawAmount: 100}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Create(&models.UserSetting{UserId: user.ID, TenantId: l.TenantId, AIDiagnoseMaxConcurrent: 5}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// EditTenantUser 编辑用户
func (l *TenantUserLogic) EditTenantUser(userId string, req tenantreq.EditTenantUserRequest) (any, error) {
	var user models.User
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Take(&user, "id = ?", userId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if req.Exp > 0 && req.Exp <= time.Now().Unix() {
		return fres.ClientErrResp(fres.StatusClientErr, "过期时间不能小于当前时间")
	}

	expChanged := req.Exp >= 0 && req.Exp != user.Exp

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		doc := map[string]any{}
		if req.NickName != "" {
			doc["nick_name"] = req.NickName
		}
		if req.Exp >= 0 {
			doc["exp"] = req.Exp
		}
		if len(doc) > 0 {
			if err = tx.Model(&user).Updates(doc).Error; err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		if req.Account != "" || req.InitPassword != "" {
			authDoc := map[string]any{}
			if req.Account != "" {
				authDoc["identifier"] = req.Account
			}
			if req.InitPassword != "" {
				pass, _ := fit.PasswordHash(req.InitPassword)
				if pass != "" {
					authDoc["credential"] = pass
				}
			}
			if err = tx.Scopes(scopes.WithTenant(l.TenantId)).Model(&models.UserAuth{}).Where("user_id = ? AND identity_type = ?", user.ID, biztype.UserIdentityTypeTenant).Updates(authDoc).Error; err != nil {
				flog.Error("", zap.Error(err))
				return err
			}
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if expChanged {
		loginlogic.ClearAllDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID)
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// DelTenantUser 删除用户
func (l *TenantUserLogic) DelTenantUser(userId string) (any, error) {
	var user models.User
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Take(&user, "id = ?", userId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if user.Roles != "" {
		return fres.ClientErrResp(fres.StatusClientErr, "该用户为租户成员，无法通过此接口删除")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Delete(&user).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Unscoped().Where("user_id = ? AND identity_type = ?", user.ID, biztype.UserIdentityTypeTenant).Delete(&models.UserAuth{}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Where("user_id = ?", user.ID).Delete(&models.UserSetting{}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Where("user_id = ?", user.ID).Delete(&models.UserAccount{}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = tx.Where("user_id = ?", user.ID).Delete(&models.UserAccountRecord{}).Error; err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		if err = l.Svc.Redis.Del(l.Ctx, rediskeys.NewUS().Key(user.ID)).Err(); err != nil {
			flog.Error("", zap.Error(err))
			return err
		}

		return nil
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	loginlogic.ClearAllDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}

// TenantUserList 查询用户列表
func (l *TenantUserLogic) TenantUserList(req tenantreq.QueryTenantUserListRequest) (any, error) {
	var rows []map[string]interface{}
	userTable := dbtable.MySQL(new(models.User).TableName())
	userAuthTable := dbtable.MySQL(models.UserAuth{}.TableName())
	loginRecordTable := dbtable.MySQL(models.LoginRecord{}.TableName())
	loginDeviceManageTable := dbtable.MySQL(models.LoginDeviceManage{}.TableName())
	userAccountTable := dbtable.MySQL(models.UserAccount{}.TableName())

	db := l.DB.
		Table(fmt.Sprintf("%s AS u", userTable)).
		Select(fmt.Sprintf(`u.*,
			(
				SELECT JSON_ARRAYAGG(
					JSON_OBJECT(
						'id', ua.id,
						'user_id', ua.user_id,
						'identifier', ua.identifier,
						'identity_type', ua.identity_type
					)
				)
				FROM %s AS ua
				WHERE ua.user_id = u.id
			) as user_auths,
			(
				SELECT JSON_OBJECT(
					'id', lr.id,
					'user_id', lr.user_id,
					'place', lr.place,
					'ip', lr.ip,
					'device_id', lr.device_id,
					'login_method', lr.login_method,
					'device_type', lr.device_type,
					'created_at', lr.created_at
				)
				FROM %s AS lr
				WHERE lr.user_id = u.id
				ORDER BY lr.created_at DESC
				LIMIT 1
			) as last_login_record,
			(
				SELECT JSON_OBJECT(
					'device_id', ldm.device_id,
					'device_name', ldm.device_name,
					'login_count', ldm.login_count
				)
				FROM %s AS ldm
				WHERE ldm.user_id = u.id
				ORDER BY ldm.updated_at DESC
				LIMIT 1
			) as last_login_device,
			(
				SELECT JSON_OBJECT(
					'income', acc.income,
					'outcome', acc.outcome,
					'balance', acc.balance,
					'freeze_amount', acc.freeze_amount,
					'withdraw_amount', acc.withdraw_amount
				)
				FROM %s AS acc
				WHERE acc.user_id = u.id
				LIMIT 1
			) as user_account
		`, userAuthTable, loginRecordTable, loginDeviceManageTable, userAccountTable)).
		Where("u.tenant_id = ? AND u.platform_id LIKE ?", l.TenantId, "3%").
		Order("u.created_at DESC")

	if req.NickName != "" {
		db = db.Where("u.nick_name LIKE ?", "%"+req.NickName+"%")
	}

	if req.Account != "" {
		db = db.Joins(fmt.Sprintf("INNER JOIN %s AS ua ON ua.user_id = u.id AND ua.identifier = ?", userAuthTable), req.Account)
	}

	if req.PlatformID != "" {
		db = db.Where("u.platform_id = ?", req.PlatformID)
	}

	if req.Status >= 0 {
		db = db.Where("u.status = ?", req.Status)
	}

	var total int64
	err := fit.HandleGormQueryError(db.Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Offset(-1).Limit(-1).Count(&total).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "获取用户列表失败")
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

// BanTenantUser 封禁用户
func (l *TenantUserLogic) BanTenantUser(req tenantreq.BanTenantUserRequest) (any, error) {
	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id,status").Take(&user, "id = ?", req.UserId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if user.Status != 0 {
		switch user.Status {
		case 1:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户已被封禁")
		case 2:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户已注销，无法封禁")
		case 3:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户已被锁定")
		case 4:
			return fres.ClientErrResp(fres.StatusClientErr, "该用户未绑定部门成员，无法封禁")
		}
		return fres.ClientErrResp(fres.StatusClientErr, "当前用户状态无法执行封禁操作")
	}

	disableCount, err := sqlutil.Count(l.DB.Model(&models.AccountDisable{}).Where("user_id = ? AND status = 1", user.ID), 1)
	if err != nil {
		flog.Error("查询封禁记录失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if disableCount > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "该用户已有进行中的封禁记录")
	}

	disable := models.AccountDisable{
		UserID: user.ID,
		Grade:  req.Grade,
		Status: 1,
	}

	switch req.Grade {
	case "TEMP":
		if req.ReleaseTime == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "临时封禁必须指定解封时间")
		}
		releaseTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.ReleaseTime, time.Local)
		if err != nil {
			return fres.ClientErrResp(fres.StatusClientErr, "解封时间格式错误，正确格式：2006-01-02 15:04:05")
		}
		if !releaseTime.After(time.Now()) {
			return fres.ClientErrResp(fres.StatusClientErr, "解封时间必须晚于当前时间")
		}
		disable.ReleaseTime = releaseTime
		disable.Describe = req.Describe
	case "FOREVER":
		if req.Describe == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "永久封禁必须填写封禁原因")
		}
		disable.Describe = req.Describe
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Model(&user).Update("status", 1).Error; err != nil {
			flog.Error("更新用户状态失败", zap.Error(err))
			return err
		}
		if err = tx.Create(&disable).Error; err != nil {
			flog.Error("创建封禁记录失败", zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		flog.Error("封禁事务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	loginlogic.ClearAllDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "封禁成功",
	}, nil
}

// UnbanTenantUser 解封用户
func (l *TenantUserLogic) UnbanTenantUser(req tenantreq.UnbanTenantUserRequest) (any, error) {
	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id,status").Take(&user, "id = ?", req.UserId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if user.Status != 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "该用户未被封禁，无需解封")
	}

	err = l.DB.Transaction(func(tx *gorm.DB) error {
		if err = tx.Model(&user).Update("status", 0).Error; err != nil {
			flog.Error("恢复用户状态失败", zap.Error(err))
			return err
		}
		if err = tx.Model(&models.AccountDisable{}).Where("user_id = ? AND status = 1", user.ID).Update("status", 2).Error; err != nil {
			flog.Error("更新封禁记录失败", zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		flog.Error("解封事务失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "解封成功",
	}, nil
}

// ForceLogoutTenantUser 强制登退租户普通用户
func (l *TenantUserLogic) ForceLogoutTenantUser(req tenantreq.ForceLogoutTenantUserRequest) (any, error) {
	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(l.TenantId)).Select("id").Take(&user, req.UserId))
	if err != nil {
		flog.Error("查询用户失败", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	loginlogic.ClearAllDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
	}, nil
}
