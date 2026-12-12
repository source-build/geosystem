package tenantlogic

import (
	"context"
	"encoding/base64"
	"fmt"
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
	DB       *gorm.DB
	Ctx      context.Context
	TenantId string
	UserId   uint
	Svc      *svc.ServiceContext
}

// CreateAdminWxAuthQrcode 创建管理员微信授权二维码
func (l *AdminWxAuthLogic) CreateAdminWxAuthQrcode(c *gin.Context) (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("role = 'tenantAdmin' AND tenant_id = ?", l.TenantId), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	if count > 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "已经存在管理员账号")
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
				"scene_str": fmt.Sprintf("bindTenant.%s", id),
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

	key := rediskeys.NewAdminWxAuth().TenantBind(id)
	auth := models.AdminWxAuthHash{
		UserId:   l.UserId,
		TenantId: l.TenantId,
	}
	_, err = l.Svc.Redis.HSet(l.Ctx, key, fit.StructConvertSlice(auth, "json")...).Result()
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	l.Svc.Redis.Expire(l.Ctx, key, 5*time.Minute)

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "生成成功",
		Result: base64.StdEncoding.EncodeToString(qrCode),
	}, nil
}

// CheckAdminWxAuthBind 查询当前租户是否已经绑定
func (l *AdminWxAuthLogic) CheckAdminWxAuthBind() (any, error) {
	count, err := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("tenant_id = ? AND user_id = ?", l.TenantId, l.UserId), 1)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: count > 0,
	}, nil
}
