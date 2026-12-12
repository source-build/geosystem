package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/online/internal/handler/wshandler"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

func WSGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("ws")

	r.GET("device/connect", wshandler.WSDeviceConnectHandler(svcCtx))
}
