package loginlogic

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/redis/go-redis/v9"
	"github.com/skip2/go-qrcode"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/internal/wechat"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/loginreq"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/consts/bizcode"
	"sourcebuild.cn/code/microservices/user/consts/bizrole"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type AdminLoginLogic struct {
	DB  *gorm.DB
	Ctx context.Context
	Svc *svc.ServiceContext
}

// AdmLogin 超级管理员登录
func (l *AdminLoginLogic) AdmLogin(request loginreq.AdmLoginRequest, c *gin.Context) (any, error) {
	if env.IsProduction() && !viper.GetBool("login_method.is_account_login") {
		return fres.ClientErrResp(fres.StatusClientErr, "账号密码登录方式已禁用，请更换其他登录方式")
	}

	if LoginCaptchaEnabled() {
		clientIP := LoginCaptchaIP(c)
		captchaOK, err := ConsumeLoginCaptcha(l.Ctx, l.Svc.Redis, request.CaptchaToken, "admin_login", clientIP)
		if err != nil {
			flog.Error("admin login captcha consume failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "验证码校验失败")
		}
		if !captchaOK {
			return fres.ClientErrResp(fres.StatusClientErr, "验证码无效或已过期，请重新验证")
		}
	}

	queryRes, err := l.Svc.Redis.Get(l.Ctx, rediskeys.AdmLoginErrCountKey+request.Identifier).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if queryRes != "" {
		num, err := strconv.Atoi(queryRes)
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, "登录失败")
		}

		if num >= 4 {
			var userAuth models.UserAuth
			userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id").Where("identity_type = ? AND identifier = ? AND credential IS NOT NULL", biztype.UserIdentityTypeAdmin, request.Identifier).Take(&userAuth))
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
			}
			if userAuthTx.RowsAffected == 0 {
				return fres.ClientErrResp(fres.StatusClientErr, "账号或密码错误")
			}

			var user models.User
			userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,role,status").Take(&user, userAuth.UserID))
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
			}

			if userTx.RowsAffected == 0 {
				return fres.ClientErrResp(fres.StatusClientErr, "账号不存在")
			}

			if user.Status == 0 {
				err = l.DB.Model(&user).Update("status", 3).Error
				if err != nil {
					flog.Error("", zap.Error(err))
				}
			}

			return fres.ClientErrResp(bizcode.AccountLock, "密码输入错误次数上限，账号已锁定")
		}
	}

	var userAuth models.UserAuth
	userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("identity_type = ? AND identifier = ? AND credential IS NOT NULL", biztype.UserIdentityTypeAdmin, request.Identifier).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}
	if userAuthTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号或密码错误")
	}

	if !fit.PasswordVerify(request.Pwd, userAuth.Credential) {
		if queryRes == "" {
			_, err = l.Svc.Redis.Set(l.Ctx, rediskeys.AdmLoginErrCountKey+request.Identifier, 0, time.Hour*5).Result()
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "登录失败")
			}
		}

		l.Svc.Redis.Incr(l.Ctx, rediskeys.AdmLoginErrCountKey+request.Identifier)

		return fres.ClientErrResp(fres.StatusClientErr, "账号或密码错误")
	}

	_, err = l.Svc.Redis.Del(l.Ctx, rediskeys.AdmLoginErrCountKey+request.Identifier).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Take(&user, userAuth.UserID))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "账号或密码错误")
	}

	if !user.HasAnyRole(bizrole.SuperAdmin) {
		return fres.ClientErrResp(fres.StatusClientErr, "您没有权限登录")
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
		Svc:         l.Svc,
	})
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

// GetRootAdminWxAuthLoginQrCode 获取超级管理员微信登录二维码
func (l *AdminLoginLogic) GetRootAdminWxAuthLoginQrCode(c *gin.Context) (any, error) {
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
				"scene_str": fmt.Sprintf("rootLogin.%s", id),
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
		UserId: 0,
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

// CheckRootLoginWxQrCodeStatus 查询超级管理员微信登录扫码状态
func (l *AdminLoginLogic) CheckRootLoginWxQrCodeStatus(id string) (any, error) {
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

// RootAdminWxQrCodeLogin 超级管理员微信二维码登录
func (l *AdminLoginLogic) RootAdminWxQrCodeLogin(id string, c *gin.Context, request loginreq.DeviceRequest) (any, error) {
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
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if !user.HasAnyRole(bizrole.SuperAdmin) {
		return fres.ClientErrResp(fres.StatusClientErr, "您没有权限登录")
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
