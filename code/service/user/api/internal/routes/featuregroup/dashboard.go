package featuregroup

import (
	"github.com/gin-gonic/gin"
	dashboardhandler "sourcebuild.cn/code/microservices/user/api/internal/handler/featurehandler/dashboard"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// DashboardGroup 仪表盘路由
func DashboardGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("dashboard")
	r.GET("context", dashboardhandler.ContextHandler(svcCtx))
	r.GET("overview", dashboardhandler.OverviewHandler(svcCtx))
}
