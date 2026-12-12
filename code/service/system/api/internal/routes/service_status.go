package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// ServiceStatusGroup 服务状态
func ServiceStatusGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("service-status")

	r.GET("list", handler.QueryServiceStatusHandler(svcCtx))
	r.GET("overview", handler.QueryServiceStatusOverviewHandler(svcCtx))
}
