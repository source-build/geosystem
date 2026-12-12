package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func carouselGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	c := g.Group("carousel")
	carouselContentGroup(c, svcCtx)
	carouselItemGroup(c, svcCtx)
}

func carouselContentGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	c := g.Group("group")
	c.GET("list/:id", tenantuserhandler.SiteCarouselGroupListHandler(svcCtx))
	c.GET("options/:id", tenantuserhandler.SiteCarouselGroupOptionsHandler(svcCtx))
	c.POST("save/:id", tenantuserhandler.SaveSiteCarouselGroupHandler(svcCtx))
	c.PUT("archive/:id", tenantuserhandler.ArchiveSiteCarouselGroupHandler(svcCtx))
}

func carouselItemGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	c := g.Group("item")
	c.GET("list/:id", tenantuserhandler.SiteCarouselItemListHandler(svcCtx))
	c.POST("save/:id", tenantuserhandler.SaveSiteCarouselItemHandler(svcCtx))
	c.PUT("sort/:id", tenantuserhandler.SortSiteCarouselItemsHandler(svcCtx))
	c.PUT("delete/:id", tenantuserhandler.DeleteSiteCarouselItemHandler(svcCtx))
	c.POST("media/reconcile/:id", tenantuserhandler.ReconcileSiteCarouselMediaHandler(svcCtx))
}
