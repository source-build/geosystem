package pushgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/pushhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func wechatJsapiEventGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("wechat-jsapi")

	r.GET("event", pushhandler.WechatJsapiCheckEventHandler(svcCtx))
	r.POST("event", pushhandler.WechatJsapiEventHandler(svcCtx))
}
