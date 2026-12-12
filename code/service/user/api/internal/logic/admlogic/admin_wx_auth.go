package admlogic

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/skip2/go-qrcode"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/internal/utils/uuidutil"
	"sourcebuild.cn/code/microservices/internal/wechat"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/models"
)

type AdminWxAuthLogic struct {
	DB  *gorm.DB
	Svc *svc.ServiceContext
}

func (l *AdminWxAuthLogic) CreateRootAdminWxAuthQrcode(c *gin.Context, userId uint) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("role = 'root'"), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "已经存在超级管理员账号")
	}

	id := uuidutil.GenerateShort22()

	accessToken, _, err := wechat.GetOffiaccountAccessToken()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	response, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/qrcode/create?access_token=%s", accessToken), fit.H{
		"expire_seconds": 60 * 5,
		"action_name":    "QR_STR_SCENE",
		"action_info": fit.H{
			"scene": fit.H{
				"scene_str": fmt.Sprintf("bindAdmin.%s", id),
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

	key := rediskeys.NewAdminWxAuth().Bind(id)
	auth := models.AdminWxAuthHash{
		UserId: userId,
		Role:   "root",
	}
	_, err = l.Svc.Redis.HSet(context.Background(), key, fit.StructConvertSlice(auth, "json")...).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	l.Svc.Redis.Expire(context.Background(), key, 5*time.Minute)

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "生成成功",
		Result: base64.StdEncoding.EncodeToString(qrCode),
	}, nil
}

// CheckRootAdminWxAuthBind 查询绑定了超级管理员账号
func (l *AdminWxAuthLogic) CheckRootAdminWxAuthBind() (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("role = 'root'"), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: count > 0,
	}, nil
}

// CreateAdminWxAuthQrcode 创建管理员微信授权二维码
func (l *AdminWxAuthLogic) CreateAdminWxAuthQrcode(c *gin.Context, userId uint) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("role = 'sysAdmin' AND status = 1"), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "存在待确认的管理员授权，请删除或完成授权后再试")
	}

	id := uuidutil.GenerateShort22()

	accessToken, _, err := wechat.GetOffiaccountAccessToken()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	response, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/qrcode/create?access_token=%s", accessToken), fit.H{
		"expire_seconds": 60 * 5,
		"action_name":    "QR_STR_SCENE",
		"action_info": fit.H{
			"scene": fit.H{
				"scene_str": fmt.Sprintf("bindAdmin.%s", id),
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

	key := rediskeys.NewAdminWxAuth().Bind(id)
	auth := models.AdminWxAuthHash{
		UserId: userId,
		Role:   "sysAdmin",
	}
	_, err = l.Svc.Redis.HSet(context.Background(), key, fit.StructConvertSlice(auth, "json")...).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	l.Svc.Redis.Expire(context.Background(), key, 5*time.Minute)

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "生成成功",
		Result: base64.StdEncoding.EncodeToString(qrCode),
	}, nil
}

// QueryAdminWxAuthList 查询管理员微信授权列表
func (l *AdminWxAuthLogic) QueryAdminWxAuthList() (any, error) {
	var list []map[string]interface{}
	err := fit.HandleGormQueryError(l.DB.Model(&models.AdminWxAuth{}).Where("role = 'sysAdmin'").Order("created_at DESC").Find(&list).Error)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: list,
	}, nil
}

// ConfirmAdminWxAuth 超级管理员确认管理员微信授权
func (l *AdminWxAuthLogic) ConfirmAdminWxAuth(id string) (any, error) {
	var rootAuth models.AdminWxAuth
	rootAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("openid").Where("role = 'root'").Take(&rootAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if rootAuthTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "还没有超级管理员账号")
	}

	var auth models.AdminWxAuth
	err = fit.HandleGormQueryError(l.DB.Take(&auth, id).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if auth.Role != "sysAdmin" {
		return fres.ClientErrResp(fres.StatusClientErr, "要确认的人员不是普通管理员")
	}

	accessToken, _, err := wechat.GetOffiaccountAccessToken()
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	response, err := new(fit.HttpUtil).POST(fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/qrcode/create?access_token=%s", accessToken), fit.H{
		"expire_seconds": 60 * 5,
		"action_name":    "QR_STR_SCENE",
		"action_info": fit.H{
			"scene": fit.H{
				"scene_str": fmt.Sprintf("rootConfirm.%d", auth.ID),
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

	key := rediskeys.NewAdminWxAuth().RootConfirm(strconv.Itoa(int(auth.ID)))
	val := models.RootConfirmAdminWxAuthHash{
		ID:     auth.ID,
		Openid: rootAuth.Openid,
	}
	_, err = l.Svc.Redis.HSet(context.Background(), key, fit.StructConvertSlice(val, "json")...).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	l.Svc.Redis.Expire(context.Background(), key, 5*time.Minute)

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "生成成功",
		Result: base64.StdEncoding.EncodeToString(qrCode),
	}, nil
}

// DeleteAdminWxAuth 删除管理员微信授权
func (l *AdminWxAuthLogic) DeleteAdminWxAuth(id string) (any, error) {
	err := l.DB.Unscoped().Delete(&models.AdminWxAuth{}, id).Error
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "删除成功",
		Result: nil,
	}, nil
}
