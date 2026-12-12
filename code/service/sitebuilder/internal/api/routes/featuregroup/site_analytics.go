package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/featurehandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func analyticsGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	a := g.Group("analytics")
	a.GET("overview/:id", featurehandler.SiteAnalyticsOverviewHandler(svcCtx))
	a.GET("trend/:id", featurehandler.SiteAnalyticsTrendHandler(svcCtx))
	a.GET("breakdown/:id", featurehandler.SiteAnalyticsBreakdownHandler(svcCtx))
	a.GET("quality/:id", featurehandler.SiteAnalyticsQualityHandler(svcCtx))
	a.GET("events/:id", featurehandler.SiteAnalyticsEventsHandler(svcCtx))
}
