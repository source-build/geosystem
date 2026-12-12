package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// MainStationPromptsGroup 主站提示词同步路由
func MainStationPromptsGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("config")
	r.GET("prompts", handler.MainStationPromptsHandler(svcCtx))
}
