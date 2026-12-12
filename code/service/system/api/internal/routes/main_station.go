package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// MainStationGroup 主站配置路由
func MainStationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("main-station")
	r.POST("verify-config", handler.MainStationConfigHandler())
}
