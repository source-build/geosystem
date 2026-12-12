package loginlogic

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-pay/gopay"
	"github.com/goccy/go-json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/payment"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/internal/wechat"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/loginreq"
	"sourcebuild.cn/code/microservices/user/api/internal/utils"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/bizcode"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/models"
)

type UserLoginLogic struct {
	DB  *gorm.DB
	Ctx context.Context
	Svc *svc.ServiceContext
}

// QueryUserMpLoginCheck 查询微信小程序code用户注册状态
func (l *UserLoginLogic) QueryUserMpLoginCheck(code string) (any, error) {
	accessTokenParams := fit.H{
		"appid":      viper.GetString("wechat.mp.appid"),
		"secret":     viper.GetString("wechat.mp.app_secret"),
		"js_code":    code,
		"grant_type": "authorization_code",
	}
	response, err := new(fit.HttpUtil).GET("https://api.weixin.qq.com/sns/jscode2session", accessTokenParams).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
	}

	var results map[string]interface{}
	if err = json.Unmarshal(response, &results); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
	}

	errCodeSource, ok := results["errcode"]
	if ok {
		errCode, ok := errCodeSource.(float64)
		if ok {
			switch errCode {
			case 40163:
				return fres.ClientErrResp(fres.StatusClientErr, "登录失败,code已被使用")
			case 40029:
				return fres.ClientErrResp(fres.StatusClientErr, "登录失败,无效的code")
			}
		}

		return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("登录失败,服务异常,%s", results["errmsg"]))
	}

	openidSource, ok := results["openid"]
	if !ok {
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试")
	}

	openid, ok := openidSource.(string)
	if !ok {
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试")
	}

	var userAuth models.UserAuth
	userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("user_id").Where("identity_type = ? AND identifier = ?", biztype.UserIdentityTypeUserWeChatMp, openid).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userAuthTx.RowsAffected == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
			Result: fit.H{
				"status": 1,
			},
		}, nil
	}

	count, err := sqlutil.Count(l.DB.Model(&models.UserAuth{}).Where("user_id = ? AND identity_type = ?", userAuth.UserID, biztype.UserIdentityTypeUserPhone), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
			Result: fit.H{
				"status": 2,
			},
		}, nil
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"status": 3,
		},
	}, nil
}

// QueryUserAlipayLoginCheck 查询支付宝小程序code用户注册状态
func (l *UserLoginLogic) QueryUserAlipayLoginCheck(code string) (any, error) {
	bm := make(gopay.BodyMap)
	bm.Set("grant_type", "authorization_code").Set("code", code)
	oauthResp, err := payment.AlipayMPClient.SystemOauthToken(context.Background(), bm)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if oauthResp.StatusCode != http.StatusOK {
		return fres.InternalErrResp(fres.StatusInternalErr, oauthResp.ErrResponse.Message)
	}

	var userAuth models.UserAuth
	userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("user_id").Where("identity_type = ? AND identifier = ?", biztype.UserIdentityTypeUserAlipayMp, oauthResp.OpenId).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userAuthTx.RowsAffected == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
			Result: fit.H{
				"status": 1,
			},
		}, nil
	}

	count, err := sqlutil.Count(l.DB.Model(&models.UserAuth{}).Where("user_id = ? AND identity_type = ?", userAuth.UserID, biztype.UserIdentityTypeUserPhone), 1)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if count == 0 {
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "查询成功",
			Result: fit.H{
				"status": 2,
			},
		}, nil
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"status": 3,
		},
	}, nil
}

// UserWxMpLogin 用户微信小程序登录
func (l *UserLoginLogic) UserWxMpLogin(request loginreq.UserWxMpLoginRequest, c *gin.Context) (any, error) {
	accessTokenParams := fit.H{
		"appid":      viper.GetString("wechat.mp.appid"),
		"secret":     viper.GetString("wechat.mp.app_secret"),
		"js_code":    request.Code,
		"grant_type": "authorization_code",
	}
	response, err := new(fit.HttpUtil).GET("https://api.weixin.qq.com/sns/jscode2session", accessTokenParams).Body()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
	}

	var results map[string]interface{}
	if err = json.Unmarshal(response, &results); err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
	}

	errCodeSource, ok := results["errcode"]
	if ok {
		errCode, ok := errCodeSource.(float64)
		if ok {
			switch errCode {
			case 40163:
				return fres.ClientErrResp(fres.StatusClientErr, "登录失败,code已被使用")
			case 40029:
				return fres.ClientErrResp(fres.StatusClientErr, "登录失败,无效的code")
			}
		}

		return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("登录失败,服务异常,%s", results["errmsg"]))
	}

	openidSource, ok := results["openid"]
	if !ok {
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试")
	}

	openid, ok := openidSource.(string)
	if !ok {
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试")
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败,外部服务错误")
	}
	defer conn.Close()

	var userAuth models.UserAuth
	userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("identity_type = ? AND identifier = ?", biztype.UserIdentityTypeUserWeChatMp, openid).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userAuthTx.RowsAffected == 0 {
		if request.PhoneNumberCode == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "未正确获取到手机号code")
		}

		accessToken, _, err := wechat.GetMpAccessToken()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}

		bodyParams := fit.H{
			"code":   request.PhoneNumberCode,
			"openid": openid,
		}
		resp, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s", accessToken), bodyParams).Body()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
		}

		var respResult map[string]interface{}
		if err = json.Unmarshal(resp, &respResult); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
		}

		respErrCodeSource, ok := respResult["errcode"]
		if ok {
			respErrCode, ok := respErrCodeSource.(float64)
			if ok {
				if respErrCode != 0 {
					switch respErrCode {
					case 40029:
						return fres.ClientErrResp(fres.StatusClientErr, "登录失败,code无效")
					case 45011:
						return fres.ClientErrResp(fres.StatusClientErr, "系统繁忙,请稍候再试")
					case 40013:
						return fres.ClientErrResp(fres.StatusClientErr, "登录失败,请求appid身份与获取code的小程序appid不匹配")
					default:
						return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("登录失败,服务异常,%v", respResult["errmsg"]))
					}
				}
			} else {
				return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("登录失败,服务异常,%v", respResult["errmsg"]))
			}
		}

		phoneInfoSource, ok := respResult["phone_info"]
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试,phone_info不存在")
		}

		phoneInfo, ok := phoneInfoSource.(map[string]interface{})
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试,phone_info格式错误")
		}

		phoneNumber, ok := phoneInfo["purePhoneNumber"].(string)
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试,phone_info格式错误, purePhoneNumber不存在")
		}

		var auth models.UserAuth
		authTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id").Where("identity_type = ? AND identifier = ?", biztype.UserIdentityTypeUserPhone, phoneNumber).Take(&auth))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if authTx.RowsAffected == 0 {
			user := models.User{
				NickName:   "用户_" + fit.NewRandom().LetterAndNumber(6),
				PlatformID: idgen.GenerateUserPlatformID(),
				LastLogin:  utils.TimePtr(time.Now()),
			}
			err = l.DB.Transaction(func(tx *gorm.DB) error {
				err = tx.Create(&user).Error
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				auths := []models.UserAuth{
					{
						UserID:       user.ID,
						Identifier:   openid,
						IdentityType: biztype.UserIdentityTypeUserWeChatMp,
					},
					{
						UserID:       user.ID,
						Identifier:   phoneNumber,
						IdentityType: biztype.UserIdentityTypeUserPhone,
					},
				}
				err = tx.Create(&auths).Error
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				if err = tx.Create(&models.UserAccount{UserId: user.ID}).Error; err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				if err = tx.Create(&models.UserSetting{UserId: user.ID, CloudStorageQuota: 0}).Error; err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				return nil
			})
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "绑定失败,服务异常")
			}

			token, err := LoginAfterSuccess(Args{
				C:          c,
				Ctx:        l.Ctx,
				DeviceName: request.DeviceName,
				DeviceId:   request.DeviceId,
				EnvType:    biztype.UserEnvTypeWeChatMp,
				User:       user,
				Svc:        l.Svc,
			})
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "绑定失败,服务异常")
			}

			return fres.ResponseOK{
				Code: fres.StatusOK,
				Msg:  "操作成功",
				Result: fit.H{
					"is_update_info": true,
					"user":           user,
					"token":          token,
				},
			}, nil
		}

		var user models.User
		userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&user, auth.UserID))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if userTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "找不到用户信息，请联系客服")
		}

		err = l.DB.Transaction(func(tx *gorm.DB) error {
			err = tx.Unscoped().Where("identity_type = ? AND user_id = ?", biztype.UserIdentityTypeUserWeChatMp, user.ID).Delete(&models.UserAuth{}).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			err = tx.Create(&models.UserAuth{
				UserID:       user.ID,
				Identifier:   openid,
				IdentityType: biztype.UserIdentityTypeUserWeChatMp,
			}).Error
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

		userAuth = auth
	}

	var auth models.UserAuth
	authTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id").Where("identity_type = ? AND user_id = ?", biztype.UserIdentityTypeUserPhone, userAuth.UserID).Take(&auth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if authTx.RowsAffected == 0 {
		if request.PhoneNumberCode == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "未正确获取到手机号code")
		}

		accessToken, _, err := wechat.GetMpAccessToken()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.ClientErrResp(fres.StatusClientErr, err.Error())
		}

		bodyParams := fit.H{
			"code":   request.PhoneNumberCode,
			"openid": openid,
		}
		resp, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s", accessToken), bodyParams).Body()
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
		}

		var respResult map[string]interface{}
		if err = json.Unmarshal(resp, &respResult); err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，服务异常")
		}

		respErrCodeSource, ok := respResult["errcode"]
		if ok {
			respErrCode, ok := respErrCodeSource.(float64)
			if ok {
				if respErrCode != 0 {
					switch respErrCode {
					case 40029:
						return fres.ClientErrResp(fres.StatusClientErr, "登录失败,code无效")
					case 45011:
						return fres.ClientErrResp(fres.StatusClientErr, "系统繁忙,请稍候再试")
					case 40013:
						return fres.ClientErrResp(fres.StatusClientErr, "登录失败,请求appid身份与获取code的小程序appid不匹配")
					default:
						return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("登录失败,服务异常,%v", respResult["errmsg"]))
					}
				}
			} else {
				return fres.InternalErrResp(fres.StatusInternalErr, fmt.Sprintf("登录失败,服务异常,%v", respResult["errmsg"]))
			}
		}

		phoneInfoSource, ok := respResult["phone_info"]
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试,phone_info不存在")
		}

		phoneInfo, ok := phoneInfoSource.(map[string]interface{})
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试,phone_info格式错误")
		}

		phoneNumber, ok := phoneInfo["purePhoneNumber"].(string)
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "登录失败，请稍后再试,phone_info格式错误, purePhoneNumber不存在")
		}

		err = l.DB.Create(&models.UserAuth{
			UserID:       userAuth.UserID,
			Identifier:   phoneNumber,
			IdentityType: biztype.UserIdentityTypeUserPhone,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("id = ?", userAuth.UserID).First(&user))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if os.Getenv("PROJECT_ENV") == string(env.Production) {
		if user.LastLogin != nil {
			s := carbon.CreateFromStdTime(*user.LastLogin).AddMinutes(viper.GetInt("service.loginInterval"))
			if s.Gt(carbon.Now()) {
				return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("频繁登录受限，请在%d分钟后再登录", carbon.Now().DiffInMinutes(s)))
			}
		}
	}

	if user.Status != 0 {
		if user.Status == 2 {
			return fres.ClientErrResp(bizcode.AccountLogOff, "账号已注销")
		}

		var disable models.AccountDisable
		disableTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("user_id = ? AND status = 1", user.ID).Take(&disable))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if disableTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "账号存在异常")
		}

		if disable.Grade == "TEMP" {
			if carbon.Now().Lt(carbon.CreateFromStdTime(disable.ReleaseTime)) {
				return fres.ClientErrResp(bizcode.StatusDisable, "你的账号已被禁用")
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

	l.DB.Model(&user).Update("last_login", time.Now())

	ClearSameTypeDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID, biztype.UserEnvTypeWeChatMp)

	token, err := LoginAfterSuccess(Args{
		C:           c,
		Ctx:         l.Ctx,
		DeviceName:  request.DeviceName,
		DeviceId:    request.DeviceId,
		EnvType:     biztype.UserEnvTypeWeChatMp,
		User:        user,
		LoginMethod: biztype.UserLoginMethodWechatMp,
		Svc:         l.Svc,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "登录成功",
		Result: fit.H{
			"is_update_info": user.NickName == "" || user.Avatar == "",
			"user":           user,
			"token":          token,
		},
	}, nil
}

// UserAlipayMpLogin 用户支付宝小程序登录
func (l *UserLoginLogic) UserAlipayMpLogin(request loginreq.UserAlipayMpLoginRequest, c *gin.Context) (any, error) {
	bm := make(gopay.BodyMap)
	bm.Set("grant_type", "authorization_code").Set("code", request.Code)
	oauthResp, err := payment.AlipayMPClient.SystemOauthToken(context.Background(), bm)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if oauthResp.StatusCode != http.StatusOK {
		return fres.InternalErrResp(fres.StatusInternalErr, oauthResp.ErrResponse.Message)
	}

	conn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败,外部服务错误")
	}
	defer conn.Close()

	var userAuth models.UserAuth
	userAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("identity_type = ? AND identifier = ?", biztype.UserIdentityTypeUserAlipayMp, oauthResp.OpenId).Take(&userAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userAuthTx.RowsAffected == 0 {
		plainText, err := payment.BizContentAESDecrypt(request.Sign, viper.GetString("alipay.mp.biz_content"))
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		var alipayResp map[string]interface{}
		if err = json.Unmarshal(plainText, &alipayResp); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		if alipayResp["mobile"] == nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "无效签名，请更换其他登录方式")
		}

		mobile, ok := alipayResp["mobile"].(string)
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "无效签名，请更换其他登录方式")
		}

		var auth models.UserAuth
		authTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id").Where("identity_type = ? AND identifier = ?", biztype.UserIdentityTypeUserPhone, mobile).Take(&auth))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if authTx.RowsAffected == 0 {
			user := models.User{
				NickName:   "用户_" + fit.NewRandom().LetterAndNumber(6),
				PlatformID: idgen.GenerateUserPlatformID(),
				LastLogin:  utils.TimePtr(time.Now()),
			}
			err = l.DB.Transaction(func(tx *gorm.DB) error {
				err = tx.Create(&user).Error
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				auths := []models.UserAuth{
					{
						UserID:       user.ID,
						Identifier:   oauthResp.OpenId,
						IdentityType: biztype.UserIdentityTypeUserAlipayMp,
					},
					{
						UserID:       user.ID,
						Identifier:   mobile,
						IdentityType: biztype.UserIdentityTypeUserPhone,
					},
				}
				err = tx.Create(&auths).Error
				if err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				if err = tx.Create(&models.UserAccount{UserId: user.ID}).Error; err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				if err = tx.Create(&models.UserSetting{UserId: user.ID, CloudStorageQuota: 0}).Error; err != nil {
					flog.Error("", zap.Error(err))
					return err
				}

				return nil
			})
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "绑定失败,服务异常")
			}

			token, err := LoginAfterSuccess(Args{
				C:          c,
				Ctx:        l.Ctx,
				DeviceName: request.DeviceName,
				DeviceId:   request.DeviceId,
				EnvType:    biztype.UserEnvTypeWeChatMp,
				User:       user,
				Svc:        l.Svc,
			})
			if err != nil {
				flog.Error("", zap.Error(err))
				return fres.InternalErrResp(fres.StatusInternalErr, "绑定失败,服务异常")
			}

			return fres.ResponseOK{
				Code: fres.StatusOK,
				Msg:  "操作成功",
				Result: fit.H{
					"is_update_info": true,
					"user":           user,
					"token":          token,
				},
			}, nil
		}

		var user models.User
		userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id").Take(&user, auth.UserID))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if userTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "用户信息不完整，请联系客服")
		}

		err = l.DB.Transaction(func(tx *gorm.DB) error {
			err = tx.Unscoped().Where("identity_type = ? AND user_id = ?", biztype.UserIdentityTypeUserAlipayMp, user.ID).Delete(&models.UserAuth{}).Error
			if err != nil {
				flog.Error("", zap.Error(err))
				return err
			}

			err = tx.Create(&models.UserAuth{
				UserID:       user.ID,
				Identifier:   oauthResp.OpenId,
				IdentityType: biztype.UserIdentityTypeUserAlipayMp,
			}).Error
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

		userAuth = auth
	}

	var auth models.UserAuth
	authTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("id,user_id").Where("identity_type = ? AND user_id = ?", biztype.UserIdentityTypeUserPhone, userAuth.UserID).Take(&auth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if authTx.RowsAffected == 0 {
		plainText, err := payment.BizContentAESDecrypt(request.Sign, viper.GetString("alipay.mp.biz_content"))
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		var alipayResp map[string]interface{}
		if err = json.Unmarshal(plainText, &alipayResp); err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}

		if alipayResp["mobile"] == nil {
			return fres.InternalErrResp(fres.StatusInternalErr, "无效签名，请更换其他登录方式")
		}

		mobile, ok := alipayResp["mobile"].(string)
		if !ok {
			return fres.InternalErrResp(fres.StatusInternalErr, "无效签名，请更换其他登录方式")
		}

		err = l.DB.Create(&models.UserAuth{
			UserID:       userAuth.UserID,
			Identifier:   mobile,
			IdentityType: biztype.UserIdentityTypeUserPhone,
		}).Error
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}
	}

	var user models.User
	userTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("id = ?", userAuth.UserID).First(&user))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if userTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "用户不存在")
	}

	if os.Getenv("PROJECT_ENV") == string(env.Production) {
		if user.LastLogin != nil {
			s := carbon.CreateFromStdTime(*user.LastLogin).AddMinutes(viper.GetInt("service.loginInterval"))
			if s.Gt(carbon.Now()) {
				return fres.ClientErrResp(fres.StatusClientErr, fmt.Sprintf("频繁登录受限，请在%d分钟后再登录", carbon.Now().DiffInMinutes(s)))
			}
		}
	}

	if user.Status != 0 {
		if user.Status == 2 {
			return fres.ClientErrResp(bizcode.AccountLogOff, "账号已注销")
		}

		var disable models.AccountDisable
		disableTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("user_id = ? AND status = 1", user.ID).Take(&disable))
		if err != nil {
			flog.Error("", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
		}

		if disableTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "账号存在异常")
		}

		if disable.Grade == "TEMP" {
			if carbon.Now().Lt(carbon.CreateFromStdTime(disable.ReleaseTime)) {
				return fres.ClientErrResp(bizcode.StatusDisable, "你的账号已被禁用")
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

	l.DB.Model(&user).Update("last_login", time.Now())

	ClearSameTypeDeviceLoginToken(l.Svc.Redis, l.Ctx, user.ID, biztype.UserEnvTypeAlipayMp)

	token, err := LoginAfterSuccess(Args{
		C:           c,
		Ctx:         l.Ctx,
		DeviceName:  request.DeviceName,
		DeviceId:    request.DeviceId,
		EnvType:     biztype.UserEnvTypeAlipayMp,
		User:        user,
		LoginMethod: biztype.UserLoginMethodAlipayMp,
		Svc:         l.Svc,
	})
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "登录失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "登录成功",
		Result: fit.H{
			"is_update_info": user.NickName == "" || user.Avatar == "",
			"user":           user,
			"token":          token,
		},
	}, nil

}
