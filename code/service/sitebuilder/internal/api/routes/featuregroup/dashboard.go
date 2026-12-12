package featuregroup

import (
	"github.com/gin-gonic/gin"
	dashboardhandler "sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/featurehandler/dashboard"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func dashboardGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("dashboard")
	r.GET("overview", dashboardhandler.OverviewHandler(svcCtx))
}
