package featurehandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
)

func SiteAnalyticsOverviewHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := analyticsLogic(c, svcCtx)
		if !ok {
			return
		}
		id, ok := analyticsID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.QuerySiteAnalyticsRequest](c)
		if !ok {
			return
		}
		resp, err := l.SiteAnalyticsOverview(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteAnalyticsTrendHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := analyticsLogic(c, svcCtx)
		if !ok {
			return
		}
		id, ok := analyticsID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.QuerySiteAnalyticsRequest](c)
		if !ok {
			return
		}
		resp, err := l.SiteAnalyticsTrend(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteAnalyticsBreakdownHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := analyticsLogic(c, svcCtx)
		if !ok {
			return
		}
		id, ok := analyticsID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.QuerySiteAnalyticsRequest](c)
		if !ok {
			return
		}
		resp, err := l.SiteAnalyticsBreakdown(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteAnalyticsQualityHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := analyticsLogic(c, svcCtx)
		if !ok {
			return
		}
		id, ok := analyticsID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.QuerySiteAnalyticsRequest](c)
		if !ok {
			return
		}
		resp, err := l.SiteAnalyticsQuality(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteAnalyticsEventsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l, ok := analyticsLogic(c, svcCtx)
		if !ok {
			return
		}
		id, ok := analyticsID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.QuerySiteAnalyticsEventsRequest](c)
		if !ok {
			return
		}
		resp, err := l.SiteAnalyticsEvents(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}
