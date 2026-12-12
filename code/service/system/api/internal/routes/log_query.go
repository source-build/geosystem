package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// LogQueryGroup 日志查询路由组
func LogQueryGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("logs")

	r.GET("list", handler.QueryLogListHandler(svcCtx))
}
