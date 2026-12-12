package handler

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/internal/types"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/receiver"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

func ReceiveCustomerNotificationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, err := receiver.LoadConfig()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": fres.StatusInternalErr, "err_msg": "客户通知接收未配置"})
			return
		}
		receiver.Receive(c, svcCtx.PG.WithContext(c.Request.Context()), config)
	}
}

func customerNotificationPage(c *gin.Context) (types.PageRequest, bool) {
	var req types.PageRequest
	if err := c.ShouldBind(&req); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误：" + err.Error()})
		return req, false
	}
	if err := fit.Validate(req); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return req, false
	}
	return req, true
}

func customerNotificationID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id必须为正整数"})
		return 0, false
	}
	return uint(id), true
}

func customerReceivedNotificationLogic(c *gin.Context, svcCtx *svc.ServiceContext) (*logic.CustomerReceivedNotificationLogic, bool) {
	userID, err := reqheader.ExtractUserId(c)
	if err != nil || userID == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无法识别当前用户"})
		return nil, false
	}
	l := &logic.CustomerReceivedNotificationLogic{
		PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context(),
		UserId: userID, TenantId: reqheader.ExtractTenantIdAllowEmpty(c),
	}
	allowed, err := l.CanViewStationNotifications()
	if err != nil {
		resp, respErr := fres.InternalErrResp(fres.StatusInternalErr, "校验通知权限失败", err)
		fres.ResponseOtel(c, resp, respErr)
		return nil, false
	}
	if !allowed {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无权查看全站通知"})
		return nil, false
	}
	if _, err := receiver.LoadConfig(); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: "客户通知未配置"})
		return nil, false
	}
	return l, true
}

func MainStationConfigHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 12<<10)
		var req struct {
			MainAPIEndpoint string `json:"main_api_endpoint" binding:"required"`
			KeyID           string `form:"key_id" json:"key_id" binding:"required,max=64"`
			PublicKeyBase64 string `form:"public_key_base64" json:"public_key_base64" binding:"required"`
			ReceivePath     string `form:"receive_path" json:"receive_path" binding:"required"`
		}
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误：" + err.Error()})
			return
		}
		mainAPIEndpoint := strings.TrimSpace(req.MainAPIEndpoint)
		keyID := strings.TrimSpace(req.KeyID)
		if keyID == "" || len(keyID) > 64 || len(req.PublicKeyBase64) > 11000 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "签名配置无效"})
			return
		}
		if err := receiver.ValidateAPIEndpoint(mainAPIEndpoint); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}
		if err := receiver.ValidateReceivePath(strings.TrimSpace(req.ReceivePath)); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}
		publicPEM, err := base64.StdEncoding.DecodeString(req.PublicKeyBase64)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "公钥格式无效"})
			return
		}
		if _, err := receiver.ParsePublicKey(publicPEM); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}
		if err := receiver.CheckMainConfig(c.Request.Context(), mainAPIEndpoint, keyID, req.PublicKeyBase64); err != nil {
			resp, respErr := fres.InternalErrResp(fres.StatusInternalErr, "主站配置校验失败", err)
			fres.ResponseOtel(c, resp, respErr)
			return
		}
		fres.ResponseOtel(c, fres.ResponseOK{Code: fres.StatusOK, Msg: "主站配置校验通过"}, nil)
	}
}

func CustomerNotificationUnreadHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := customerReceivedNotificationLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.CustomerNotificationUnread()
		fres.ResponseOtel(c, resp, err)
	}
}

func CustomerReceivedNotificationListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := customerNotificationPage(c)
		if !ok {
			return
		}
		l, ok := customerReceivedNotificationLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.CustomerNotificationList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CustomerNotificationDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := customerNotificationID(c)
		if !ok {
			return
		}
		l, ok := customerReceivedNotificationLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.CustomerNotificationDetail(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CustomerNotificationBannerHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := customerReceivedNotificationLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := l.CustomerNotificationBanner()
		fres.ResponseOtel(c, resp, err)
	}
}
