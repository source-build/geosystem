package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func siteGroup(r *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	g := r.Group("site")

	projectGroup(g, svcCtx)
	cityStationGroup(g, svcCtx)
	revisionGroup(g, svcCtx)
	buildGroup(g, svcCtx)
	refinementGroup(g, svcCtx)
	carouselGroup(g, svcCtx)
	articleGroup(g, svcCtx)
}

func projectGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	p := g.Group("project")

	p.POST("create", tenantuserhandler.CreateSiteProjectHandler(svcCtx))
	p.GET("list", tenantuserhandler.SiteProjectListHandler(svcCtx))
	p.GET("detail/:id", tenantuserhandler.GetSiteProjectHandler(svcCtx))
	p.PUT("edit/:id", tenantuserhandler.UpdateSiteProjectHandler(svcCtx))
	p.DELETE("delete/:id", tenantuserhandler.DeleteSiteProjectHandler(svcCtx))
	p.GET("publication/:id", tenantuserhandler.SitePublicationHandler(svcCtx))
	p.POST("publish/:id", tenantuserhandler.PublishSiteProjectHandler(svcCtx))
	p.POST("unpublish/:id", tenantuserhandler.UnpublishSiteProjectHandler(svcCtx))
}

func cityStationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	c := g.Group("city")

	c.POST("create/:id", tenantuserhandler.CreateCityStationsHandler(svcCtx))
	c.GET("list/:id", tenantuserhandler.CityStationListHandler(svcCtx))
	c.PUT("edit/:id", tenantuserhandler.UpdateCityStationHandler(svcCtx))
}

func revisionGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("revision")

	r.GET("list/:id", tenantuserhandler.SiteRevisionListHandler(svcCtx))
	r.GET("detail/:id", tenantuserhandler.GetSiteRevisionHandler(svcCtx))
}

func buildGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	b := g.Group("build")

	b.POST("publish/:id", tenantuserhandler.CreateSiteBuildHandler(svcCtx))
	b.GET("quote/:id", tenantuserhandler.SiteBuildQuoteHandler(svcCtx))
	b.POST("cancel/:id", tenantuserhandler.CancelSiteBuildHandler(svcCtx))
	b.POST("retry/:id", tenantuserhandler.RetrySiteBuildHandler(svcCtx))
	b.POST("settle/:id", tenantuserhandler.SettleSiteBuildHandler(svcCtx))
	b.GET("detail/:id", tenantuserhandler.GetSiteBuildHandler(svcCtx))
	b.GET("list/:id", tenantuserhandler.SiteBuildListHandler(svcCtx))
	b.GET("preview/:id", tenantuserhandler.PreviewSiteBuildHandler(svcCtx))
	b.GET("preview-module/:id", tenantuserhandler.PreviewSiteBuildModuleHandler(svcCtx))
	b.GET("download/:id", tenantuserhandler.DownloadSiteBuildHandler(svcCtx))
	b.GET("artifact/list/:id", tenantuserhandler.SiteArtifactListHandler(svcCtx))
}
