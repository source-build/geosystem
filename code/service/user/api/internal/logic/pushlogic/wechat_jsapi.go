package pushlogic

import (
	"context"
	"crypto/sha1"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4/json"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/pushreq"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
	"sourcebuild.cn/code/microservices/user/models"
)

type WechatJsapiLogic struct {
	DB      *gorm.DB
	Ctx     context.Context
	Request pushreq.WechatWebEventPushRequest
	C       *gin.Context
	Svc     *svc.ServiceContext
}

// WechatJsapiCheckEvent 公众号接入校验
func (l *WechatJsapiLogic) WechatJsapiCheckEvent(req pushreq.WechatWebCheckEventPushRequest, c *gin.Context) {
	tmpArr := []string{viper.GetString("wechat.web.response_token"), req.Timestamp, req.Nonce}
	sort.Strings(tmpArr)
	sha1Str := sha1.New()
	sha1Str.Write([]byte(strings.Join(tmpArr, "")))
	signature := fmt.Sprintf("%x", sha1Str.Sum(nil))

	if signature == req.Signature {
		c.String(http.StatusOK, req.Echostr)
		return
	}

	c.String(http.StatusOK, "null")
}

// EventController 事件推送控制器
func (l *WechatJsapiLogic) EventController() {
	env.Then(env.Development, func() {
		marshal, _ := json.Marshal(&l.Request)
		fmt.Println("微信公众号事件推送控制器", string(marshal))
	})

	if l.Request.MsgType == "event" {
		switch l.Request.Event {
		case "SCAN":
			l.scanParamQrCodeEventPushLogic()
			return
		case "subscribe":
		case "unsubscribe":
		}
	}

	l.C.String(http.StatusOK, "success")
}

func (l *WechatJsapiLogic) scanParamQrCodeEventPushLogic() {
	param := strings.Split(l.Request.EventKey, ".")
	eventType := param[0]

	if eventType == "bindTenant" {
		l.handleBindTenantSubscribe(param[1])
		return
	}

	if eventType == "bindAdmin" {
		l.handleBindAdminSubscribe(param[1])
		return
	}

	if eventType == "rootConfirm" {
		l.handleRootConfirmAdminSubscribe(param[1])
		return
	}

	if eventType == "tenantLogin" {
		l.handleTenantLoginSubscribe(param[1])
		return
	}

	if eventType == "rootLogin" {
		l.handleRootLoginSubscribe(param[1])
		return
	}

	l.C.String(http.StatusOK, "success")
}

func (l *WechatJsapiLogic) handleBindAdminSubscribe(id string) {
	key := rediskeys.NewAdminWxAuth().Bind(id)
	exists, err := l.Svc.Redis.Exists(l.Ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("查询缓存失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	if exists == 0 {
		l.C.String(http.StatusOK, "success")
		return
	}

	var auth models.AdminWxAuthHash
	if err = l.Svc.Redis.HGetAll(l.Ctx, key).Scan(&auth); err != nil {
		l.C.String(http.StatusOK, "success")
		return
	}

	if auth.Role == "root" {
		count, err := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("role = 'root'"), 1)
		if err != nil {
			l.C.String(http.StatusOK, "success")
			return
		}
		if count > 0 {
			msg, err := xml.Marshal(&WechatResponseTextMsg{
				ToUserName:   l.Request.FromUserName,
				FromUserName: l.Request.ToUserName,
				CreateTime:   time.Now().Unix(),
				MsgType:      "text",
				Content:      "绑定管理员账号失败，已存在超级管理员账号，不能重复绑定。",
			})
			if err != nil {
				flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
				l.C.String(http.StatusOK, "success")
				return
			}
			_, _ = l.C.Writer.Write(msg)
			return
		}
	} else {
		count, _ := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("role = ? AND openid = ?", auth.Role, l.Request.FromUserName), 1)
		if count > 0 {
			msg, err := xml.Marshal(&WechatResponseTextMsg{
				ToUserName:   l.Request.FromUserName,
				FromUserName: l.Request.ToUserName,
				CreateTime:   time.Now().Unix(),
				MsgType:      "text",
				Content:      "绑定管理员账号失败，相同的微信用户账号已存在，不能重复绑定。",
			})
			if err != nil {
				flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
				l.C.String(http.StatusOK, "success")
				return
			}
			_, _ = l.C.Writer.Write(msg)
			return
		}
	}

	go func() {
		wxAuth := models.AdminWxAuth{
			UserID:   auth.UserId,
			TenantId: auth.TenantId,
			Openid:   l.Request.FromUserName,
			Role:     auth.Role,
			Status:   1,
		}
		if auth.Role == "root" {
			wxAuth.Status = 2
		}
		err = l.DB.Create(&wxAuth).Error
		if err != nil {
			flog.Error("新增管理员微信授权失败", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		l.Svc.Redis.Del(l.Ctx, key)
	}()

	if auth.Role == "root" {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      fmt.Sprintf("🎉 绑定管理员账号成功，角色为 %s。", auth.Role),
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	msg, err := xml.Marshal(&WechatResponseTextMsg{
		ToUserName:   l.Request.FromUserName,
		FromUserName: l.Request.ToUserName,
		CreateTime:   time.Now().Unix(),
		MsgType:      "text",
		Content:      fmt.Sprintf("🎆 授权人员已创建(未生效)，需要超级管理员确认后正式生效。角色为 %s。", auth.Role),
	})
	if err != nil {
		flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	_, _ = l.C.Writer.Write(msg)
}

func (l *WechatJsapiLogic) handleRootConfirmAdminSubscribe(id string) {
	key := rediskeys.NewAdminWxAuth().RootConfirm(id)
	exists, err := l.Svc.Redis.Exists(l.Ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("查询缓存失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	if exists == 0 {
		l.C.String(http.StatusOK, "success")
		return
	}

	var auth models.RootConfirmAdminWxAuthHash
	if err = l.Svc.Redis.HGetAll(l.Ctx, key).Scan(&auth); err != nil {
		l.C.String(http.StatusOK, "success")
		return
	}

	if auth.Openid != l.Request.FromUserName {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "🙅你不是超级管理员，没有授权权限。",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	var wxAuth models.AdminWxAuth
	err = fit.HandleGormQueryError(l.DB.Select("id,role,status").Take(&wxAuth, auth.ID).Error)
	if err != nil {
		flog.Error("", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}

	if wxAuth.Status != 1 {
		l.C.String(http.StatusOK, "success")
		return
	}

	go func() {
		err = l.DB.Model(&wxAuth).Update("status", 2).Error
		if err != nil {
			flog.Error("更新管理员微信授权状态失败", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		l.Svc.Redis.Del(l.Ctx, key)
	}()

	msg, err := xml.Marshal(&WechatResponseTextMsg{
		ToUserName:   l.Request.FromUserName,
		FromUserName: l.Request.ToUserName,
		CreateTime:   time.Now().Unix(),
		MsgType:      "text",
		Content:      fmt.Sprintf("🎉授权人员已确认生效，角色为 %s。", wxAuth.Role),
	})
	if err != nil {
		flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	_, _ = l.C.Writer.Write(msg)
}

func (l *WechatJsapiLogic) handleBindTenantSubscribe(id string) {
	key := rediskeys.NewAdminWxAuth().TenantBind(id)
	exists, err := l.Svc.Redis.Exists(l.Ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("查询缓存失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	if exists == 0 {
		l.C.String(http.StatusOK, "success")
		return
	}

	var auth models.AdminWxAuthHash
	if err = l.Svc.Redis.HGetAll(l.Ctx, key).Scan(&auth); err != nil {
		l.C.String(http.StatusOK, "success")
		return
	}

	count, _ := sqlutil.Count(l.DB.Model(&models.AdminWxAuth{}).Where("tenant_id = ? AND openid = ? AND user_id = ?", auth.TenantId, l.Request.FromUserName, auth.UserId), 1)
	if count > 0 {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "绑定管理员账号失败，相同的微信用户账号已存在，不能重复绑定。",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	go func() {
		wxAuth := models.AdminWxAuth{
			UserID:   auth.UserId,
			TenantId: auth.TenantId,
			Openid:   l.Request.FromUserName,
			Role:     "tenantAdmin",
			Status:   2,
		}
		err = l.DB.Create(&wxAuth).Error
		if err != nil {
			flog.Error("新增管理员微信授权失败", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		l.Svc.Redis.Del(l.Ctx, key)
	}()

	msg, err := xml.Marshal(&WechatResponseTextMsg{
		ToUserName:   l.Request.FromUserName,
		FromUserName: l.Request.ToUserName,
		CreateTime:   time.Now().Unix(),
		MsgType:      "text",
		Content:      "✅恭喜你，绑定管理员账号成功，现在可以使用当前微信进行扫码登录啦！",
	})
	if err != nil {
		flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	_, _ = l.C.Writer.Write(msg)
}

func (l *WechatJsapiLogic) handleTenantLoginSubscribe(id string) {
	key := rediskeys.NewUserLogin().WxQrCodeLogin(id)
	exists, err := l.Svc.Redis.Exists(l.Ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		l.C.String(http.StatusOK, "success")
		return
	}
	if exists == 0 {
		l.C.String(http.StatusOK, "success")
		return
	}

	status, err := l.Svc.Redis.HGet(l.Ctx, key, "status").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	if status == "success" {
		l.C.String(http.StatusOK, "success")
		return
	}

	var adminWxAuth models.AdminWxAuth
	adminWxAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("openid = ? AND role = ? AND status = 2", l.Request.FromUserName, "tenantAdmin").Take(&adminWxAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}

	if adminWxAuthTx.RowsAffected == 0 {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "☹️很遗憾，你当前微信未绑定任何管理员账号，不能使用该账号进行登录。",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	l.Svc.Redis.HSet(l.Ctx, key, "user_id", adminWxAuth.UserID, "tenant_id", adminWxAuth.TenantId, "status", "success")

	var tenant models.Tenant
	tenantTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("tenant_name,expire_time").Take(&tenant, "tenant_id = ?", adminWxAuth.TenantId))
	if err != nil {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "✅ 登录成功！",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	if tenantTx.RowsAffected == 0 {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "✅ 登录成功！",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	if tenant.ExpireTime != nil && carbon.Now().Gte(carbon.CreateFromStdTime(*tenant.ExpireTime)) {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "☹️ 登录失败，你所属的租户已过期，如果你是租户管理员，请与平台商务人员处理。",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	msg, err := xml.Marshal(&WechatResponseTextMsg{
		ToUserName:   l.Request.FromUserName,
		FromUserName: l.Request.ToUserName,
		CreateTime:   time.Now().Unix(),
		MsgType:      "text",
		Content:      "✅ 登录成功，" + tenant.TenantName,
	})
	if err != nil {
		flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	_, _ = l.C.Writer.Write(msg)
}

func (l *WechatJsapiLogic) handleRootLoginSubscribe(id string) {
	key := rediskeys.NewUserLogin().WxQrCodeLogin(id)
	exists, err := l.Svc.Redis.Exists(l.Ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		l.C.String(http.StatusOK, "success")
		return
	}
	if exists == 0 {
		l.C.String(http.StatusOK, "success")
		return
	}

	status, err := l.Svc.Redis.HGet(l.Ctx, key, "status").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	if status == "success" {
		l.C.String(http.StatusOK, "success")
		return
	}

	var adminWxAuth models.AdminWxAuth
	adminWxAuthTx, err := fit.HandleGormQueryErrorFromTx(l.DB.Where("openid = ? AND role = ? AND status = 2", l.Request.FromUserName, "root").Take(&adminWxAuth))
	if err != nil {
		flog.Error("", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}

	if adminWxAuthTx.RowsAffected == 0 {
		msg, err := xml.Marshal(&WechatResponseTextMsg{
			ToUserName:   l.Request.FromUserName,
			FromUserName: l.Request.ToUserName,
			CreateTime:   time.Now().Unix(),
			MsgType:      "text",
			Content:      "☹️很遗憾，你当前微信未绑定任何超级管理员账号，不能使用该账号进行登录。",
		})
		if err != nil {
			flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
			l.C.String(http.StatusOK, "success")
			return
		}
		_, _ = l.C.Writer.Write(msg)
		return
	}

	l.Svc.Redis.HSet(l.Ctx, key, "user_id", adminWxAuth.UserID, "status", "success")

	msg, err := xml.Marshal(&WechatResponseTextMsg{
		ToUserName:   l.Request.FromUserName,
		FromUserName: l.Request.ToUserName,
		CreateTime:   time.Now().Unix(),
		MsgType:      "text",
		Content:      "✅ 登录成功，超级管理员！",
	})
	if err != nil {
		flog.Error("响应文本消息编码失败，err:%s", zap.Error(err))
		l.C.String(http.StatusOK, "success")
		return
	}
	_, _ = l.C.Writer.Write(msg)
}
