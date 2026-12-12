package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// WechatWebGroup 微信公众号
func WechatWebGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("wechat-web")

	r.GET("menus", handler.QueryWechatWebMenuHandler(svcCtx))
	r.POST("menus", handler.SaveWechatWebMenuHandler(svcCtx))
	r.PUT("release-menus", handler.ReleaseWechatWebMenuHandler(svcCtx))
}
