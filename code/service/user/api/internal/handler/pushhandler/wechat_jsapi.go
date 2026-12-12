package pushhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/pushlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/pushreq"
)

func WechatJsapiCheckEventHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req pushreq.WechatWebCheckEventPushRequest
		if err := c.ShouldBind(&req); err != nil {
			c.String(http.StatusBadRequest, "参数校验失败，err:%s", err.Error())
			return
		}

		(&pushlogic.WechatJsapiLogic{Ctx: c.Request.Context(), Svc: svcCtx}).WechatJsapiCheckEvent(req, c)
	}
}

func WechatJsapiEventHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req pushreq.WechatWebEventPushRequest
		if err := c.ShouldBindXML(&req); err != nil {
			c.String(http.StatusBadRequest, "参数解析失败，err:%s", err.Error())
			return
		}

		(&pushlogic.WechatJsapiLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Request: req, C: c, Svc: svcCtx}).EventController()
	}
}
