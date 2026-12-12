package loginlogic

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/redis/go-redis/v9"
	"github.com/skip2/go-qrcode"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/conver"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/internal/wechat"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/loginreq"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/consts/bizcode"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type TenantLoginLogic struct {
	DB  *gorm.DB
	Ctx context.Context
	Svc *svc.ServiceContext
}

// TenantLogin 租户端口登录
func (l *TenantLoginLogic) TenantLogin(request loginreq.TenantLoginRequest, c *gin.Context) (any, error) {
	loginKey := rediskeys.NewUserLogin()
	clientIP := LoginCaptchaIP(c)
	if LoginCaptchaEnabled() {
		captchaOK, err := ConsumeLoginCaptcha(l.Ctx, l.Svc.Redis, request.CaptchaToken, "tenant_login", clientIP)
		if err != nil {
			flog.Error("tenant login captcha consume failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "验证码校验失败")
		}
		if !captchaOK {
			return fres.ClientErrResp(fres.StatusClientErr, "验证码无效或已过期，请重新验证")
		}
	}

	passwordCountKey := loginKey.TenantLoginPasswordCount(request.TenantId, request.Identifier)
	ipLockKey := loginKey.TenantLoginIpLock(request.TenantId, clientIP, request.Identifier)
	accountLockKey := loginKey.TenantLoginAccountLock(request.TenantId, request.Identifier)

	if is, err := l.Svc.Redis.Exists(l.Ctx, accountLockKey).Result(); err == nil && is > 0 {
		ttl, _ := l.Svc.Redis.TTL(l.Ctx, accountLockKey).Result()
		return fres.ClientErrResp(bizcode.AccountLock, fmt.Sprintf("密码输入错误次数过多，账号已锁定，请%d分钟后再试", int(ttl.Minutes())+1))
	}

	if is, err := l.Svc.Redis.Exists(l.Ctx, ipLockKey).Result(); err == nil && is > 0 {
		return fres.ClientErrResp(bizcode.AccountLock, "密码输入错误次数过多，IP已被锁定，请稍后再试")
	}

	var userAuth models.UserAuth
	userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Scopes(scopes.WithTenant(request.TenantId)).Where("identity_type = ? AND identifier = ? AND credential IS NOT NULL", biztype.UserIdentityTypeTenant, request.Identifier).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userAuthTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号或密码错误")
	}

	if !fit.PasswordVerify(request.Pwd, userAuth.Credential) {
		count, err := l.Svc.Redis.Incr(l.Ctx, passwordCountKey).Result()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败")
		}

		if count == 1 {
			l.Svc.Redis.Expire(l.Ctx, passwordCountKey, 2*time.Hour)
		}

		if count >= 5 {
			l.Svc.Redis.Set(l.Ctx, accountLockKey, count, time.Hour)
			return fres.ClientErrResp(bizcode.AccountLock, "密码输入错误次数过多，账号已锁定1小时")
		}

		if count >= 3 {
			l.Svc.Redis.Set(l.Ctx, ipLockKey, count, 30*time.Minute)
			return fres.ClientErrResp(bizcode.AccountLock, "密码输入错误次数过多，IP已被锁定")
		}

		remain := 3 - count
		return fres.ClientErrResp(bizcode.AccountLock, fmt.Sprintf("密码输入错误，还可输入%d次", remain))
	}

	l.Svc.Redis.Del(l.Ctx, passwordCountKey, ipLockKey)

	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&user, userAuth.UserID))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户信息异常，请联系客服人员处理")
	}

	if user.TenantId == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你不是该租户的所属账号")
	}

	if user.Exp > 0 && time.Now().Unix() > user.Exp {
		return fres.ClientErrResp(fres.StatusClientErr, "你的账号已过期，无法登录")
	}

	var tenant models.Tenant
	tenantTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("tenant_id,status,tenant_name,expire_time").Take(&tenant, "tenant_id = ?", user.TenantId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if tenantTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户不存在")
	}

	if tenant.TenantId != request.TenantId {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你不是该租户所属账号")
	}

	if tenant.Status == 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你所属的租户已被禁用，如果你是租户管理员，请联系客服人员处理。")
	}

	if tenant.Status == 3 {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你所属的租户已注销，如果你是租户管理员，请联系客服人员处理。")
	}

	if tenant.ExpireTime != nil {
		if carbon.Now().Gte(carbon.CreateFromStdTime(*tenant.ExpireTime)) {
			return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你所属的租户已过期，如果你是租户管理员，请联系客服人员处理。")
		}
	}

	if user.Status != 0 {
		if user.Status == 2 {
			return fres.ClientErrResp(fres.StatusClientErr, "账号已注销，无法登录")
		}

		if user.Status == 3 {
			return fres.ClientErrResp(bizcode.AccountLock, "账号已被锁定，请联系管理员")
		}

		if user.Status == 4 {
			return fres.ClientErrResp(fres.StatusClientErr, "账号未绑定任何部门，无法登录")
		}

		var disable models.AccountDisable
		disableTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("user_id = ? AND status = 1", user.ID).Take(&disable))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		var isUn bool
		if disableTx.RowsAffected > 0 {
			if disable.Grade == "TEMP" {
				if carbon.Now().Lt(carbon.CreateFromStdTime(disable.ReleaseTime)) {
					return fres.ClientErrRespResult(bizcode.StatusDisable, "账号存在异常", fit.H{"describe": disable.Describe, "release_time": disable.ReleaseTime})
				}

				err = l.DB.Transaction(func(tx *gorm.DB) error {
					err = tx.Model(&disable).Update("status", 2).Error
					if err != nil {
						flog.Error("", zap.Error(err))
						return err
					}

					err = tx.Model(&user).Update("status", 0).Error
					if err != nil {
						flog.Error("", zap.Error(err))
						return err
					}

					isUn = true

					return nil
				})
				if err != nil {
					flog.Error("", zap.Error(err))
					return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
				}
			} else if disable.Grade == "FOREVER" {
				return fres.ClientErrResp(bizcode.AccountLastingDisable, disable.Describe)
			}
		}

		if !isUn {
			return fres.ClientErrResp(fres.StatusClientErr, "账号存在异常")
		}
	}

	tk := loginKey.TenantInfo(tenant.TenantId)
	is, err := l.Svc.Redis.Exists(l.Ctx, tk).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if is == 0 {
		tInfo := rediskeys.TenantInfoCache{
			Tid:  tenant.TenantId,
			Name: tenant.TenantName,
		}
		if tenant.ExpireTime != nil {
			tInfo.Ex = tenant.ExpireTime.Unix()
		}
		err = l.Svc.Redis.HSet(l.Ctx, tk, conver.StructToSlice(tInfo, "json")...).Err()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
	} else {
		if tenant.ExpireTime != nil || tenant.TenantId == "000000" {
			var expireTime int64
			if tenant.ExpireTime != nil {
				expireTime = tenant.ExpireTime.Unix()
			}
			if tenant.TenantId == "000000" {
				expireTime = carbon.Now().AddYears(10).Timestamp()
			}

			err = l.Svc.Redis.HSet(l.Ctx, tk, "ex", expireTime).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
			}
		}
	}

	ClearSameTypeDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID, request.EnvType)

	args := Args{
		C:           c,
		Ctx:         l.Ctx,
		DeviceName:  request.DeviceName,
		DeviceId:    request.DeviceId,
		EnvType:     biztype.UserEnvTypeTypeWeb,
		User:        user,
		LoginMethod: biztype.UserLoginMethodAdmin,
		TenantId:    tenant.TenantId,
		Svc:         l.Svc,
	}
	if user.Exp > 0 {
		args.ExpireTime = user.Exp
	}
	token, err := LoginAfterSuccess(args)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败")
	}

	l.DB.Model(&user).Update("last_login", time.Now())

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"user":  user,
			"token": token,
		},
	}, nil
}

// GetTenantAdminWxAuthLoginQrCode 获取租户微信登录二维码
func (l *TenantLoginLogic) GetTenantAdminWxAuthLoginQrCode(c *gin.Context) (any, error) {
	wxKey := rediskeys.NewAdminWxAuth().IPFreeze(reqheader.RemoteIp(c))
	if is, err := l.Svc.Redis.Exists(l.Ctx, wxKey).Result(); err == nil && is > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "频繁登录，请休息一会吧！")
	}

	err := l.Svc.Redis.Set(l.Ctx, wxKey, "1", time.Second*5).Err()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	id := uuidutil.GenerateShort22()
	accessToken, _, err := wechat.GetOffiaccountAccessToken()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	response, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/qrcode/create?access_token=%s", accessToken), fit.H{
		"expire_seconds": 60 * 2,
		"action_name":    "QR_STR_SCENE",
		"action_info": fit.H{
			"scene": fit.H{
				"scene_str": fmt.Sprintf("tenantLogin.%s", id),
			},
		},
	}).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	var result map[string]interface{}
	if err = json.Unmarshal(response, &result); err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if result["errcode"] != nil {
		code, ok := result["errcode"].(float64)
		if code != 0 || !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, result["errmsg"].(string))
		}
	}

	qrCode, err := qrcode.Encode(result["url"].(string), qrcode.Medium, 256)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	key := rediskeys.NewUserLogin().WxQrCodeLogin(id)
	auth := models.WxQrCodeAuthHash{
		UserId:   0,
		TenantId: "",
	}
	_, err = l.Svc.Redis.HSet(l.Ctx, key, fit.StructConvertSlice(auth, "json")...).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	l.Svc.Redis.Expire(l.Ctx, key, 2*time.Minute)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "生成成功",
		Result: fit.H{
			"qrcode": base64.StdEncoding.EncodeToString(qrCode),
			"id":     id,
		},
	}, nil
}

// CheckTenantLoginWxQrCodeStatus 查询租户微信登录扫码状态
func (l *TenantLoginLogic) CheckTenantLoginWxQrCodeStatus(id string) (any, error) {
	key := rediskeys.NewUserLogin().WxQrCodeLogin(id)
	if is, err := l.Svc.Redis.Exists(l.Ctx, key).Result(); err == nil && is == 0 {
		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "二维码不存在",
			Result: 3,
		}, nil
	}

	status, err := l.Svc.Redis.HGet(l.Ctx, key, "status").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if status != "success" {
		if status == "notBind" {
			return fres.ResponseOK{
				Code:   fres.StatusOK,
				Msg:    "查询成功",
				Result: 2,
			}, nil
		}

		return fres.ResponseOK{
			Code:   fres.StatusOK,
			Msg:    "查询成功",
			Result: 0,
		}, nil
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: 1,
	}, nil
}

// TenantWxQrCodeLogin 租户微信二维码登录
func (l *TenantLoginLogic) TenantWxQrCodeLogin(id string, c *gin.Context, request loginreq.DeviceRequest) (any, error) {
	loginKey := rediskeys.NewUserLogin()
	wxQrCodeLogin := loginKey.WxQrCodeLogin(id)
	if is, err := l.Svc.Redis.Exists(l.Ctx, wxQrCodeLogin).Result(); err == nil && is == 0 {
		return fres.ClientErrResp(bizcode.RecordNotFound, "二维码不存在")
	}

	var auth models.WxQrCodeAuthHash
	err := l.Svc.Redis.HGetAll(l.Ctx, wxQrCodeLogin).Scan(&auth)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if auth.Status != "success" {
		if auth.Status == "notBind" {
			return fres.ClientErrResp(bizcode.RecordNotFound, "你还未绑定微信")
		}
		return fres.ClientErrResp(bizcode.RecordNotFound, "二维码不存在")
	}

	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&user, auth.UserId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号或密码错误")
	}

	if user.TenantId == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你不是该租户所属账号")
	}

	var tenant models.Tenant
	tenantTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("tenant_id,status,tenant_name,expire_time").Take(&tenant, "tenant_id = ?", user.TenantId))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if tenantTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "租户不存在")
	}

	if tenant.TenantId != auth.TenantId {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你不是该租户所属账号")
	}

	if tenant.Status == 1 {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你所属的租户已被禁用，如果你是租户管理员，请与商务人员处理。")
	}

	if tenant.Status == 3 {
		return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你所属的租户已注销，如果你是租户管理员，请与商务人员处理。")
	}

	if tenant.ExpireTime != nil {
		if carbon.Now().Gte(carbon.CreateFromStdTime(*tenant.ExpireTime)) {
			return fres.ClientErrResp(fres.StatusClientErr, "无法登录，你所属的租户已过期，如果你是租户管理员，请与商务人员处理。")
		}
	}

	if user.Status != 0 {
		if user.Status == 3 {
			return fres.ClientErrResp(bizcode.AccountLock, "账号已被锁定，请联系管理员")
		}

		if user.Status == 2 {
			return fres.ClientErrResp(fres.StatusClientErr, "账号已注销，无法登录")
		}

		var disable models.AccountDisable
		disableTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("user_id = ? AND status = 1", user.ID).Take(&disable))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if tenant.Status == 0 {
			if disableTx.RowsAffected > 0 {
				return fres.ClientErrResp(fres.StatusClientErr, "账号存在异常")
			}

			if disable.Grade == "TEMP" {
				if carbon.Now().Lt(carbon.CreateFromStdTime(disable.ReleaseTime)) {
					return fres.ClientErrResp(bizcode.StatusDisable, "账号存在异常")
				}

				err = l.DB.Transaction(func(tx *gorm.DB) error {
					err = tx.Model(&disable).Update("status", 2).Error
					if err != nil {
						return err
					}

					err = tx.Model(&user).Update("status", 0).Error
					if err != nil {
						return err
					}

					return nil
				})
				if err != nil {
					flog.Error("", zap.Error(err))
					return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
				}
			} else if disable.Grade == "FOREVER" {
				return fres.ClientErrResp(bizcode.AccountLastingDisable, disable.Describe)
			}
		}
	}

	tk := loginKey.TenantInfo(tenant.TenantId)
	is, err := l.Svc.Redis.Exists(l.Ctx, tk).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if is == 0 {
		tInfo := rediskeys.TenantInfoCache{
			Tid:  tenant.TenantId,
			Name: tenant.TenantName,
		}
		if tenant.ExpireTime != nil {
			tInfo.Ex = tenant.ExpireTime.Unix()
		}
		err = l.Svc.Redis.HSet(l.Ctx, tk, conver.StructToSlice(tInfo, "json")...).Err()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
	} else {
		if tenant.ExpireTime != nil || tenant.TenantId == "000000" {
			var expireTime int64
			if tenant.ExpireTime != nil {
				expireTime = tenant.ExpireTime.Unix()
			}
			if tenant.TenantId == "000000" {
				expireTime = carbon.Now().AddYears(10).Timestamp()
			}

			err = l.Svc.Redis.HSet(l.Ctx, tk, "ex", expireTime).Err()
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
			}
		}
	}

	ClearSameTypeDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID, request.EnvType)

	token, err := LoginAfterSuccess(Args{
		C:           c,
		Ctx:         l.Ctx,
		DeviceName:  request.DeviceName,
		DeviceId:    request.DeviceId,
		EnvType:     biztype.UserEnvTypeTypeWeb,
		User:        user,
		LoginMethod: biztype.UserLoginMethodAdmin,
		TenantId:    tenant.TenantId,
		Svc:         l.Svc,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败")
	}

	l.DB.Model(&user).Update("last_login", time.Now())

	l.Svc.Redis.Del(l.Ctx, wxQrCodeLogin)

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"user":  user,
			"token": token,
		},
	}, nil
}
