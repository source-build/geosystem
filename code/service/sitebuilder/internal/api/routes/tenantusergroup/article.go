package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func articleGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	a := g.Group("article")
	articleCategoryGroup(a, svcCtx)
	a.GET("list/:id", tenantuserhandler.SiteArticleListHandler(svcCtx))
	a.GET("detail/:id", tenantuserhandler.GetSiteArticleHandler(svcCtx))
	a.POST("save/:id", tenantuserhandler.SaveSiteArticleHandler(svcCtx))
	a.POST("publish/:id", tenantuserhandler.PublishSiteArticleHandler(svcCtx))
	a.POST("unpublish/:id", tenantuserhandler.UnpublishSiteArticleHandler(svcCtx))
	a.POST("media/reconcile/:id", tenantuserhandler.ReconcileSiteArticleMediaHandler(svcCtx))
}

func articleCategoryGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	c := g.Group("category")
	c.GET("list/:id", tenantuserhandler.SiteArticleCategoryListHandler(svcCtx))
	c.GET("options/:id", tenantuserhandler.SiteArticleCategoryOptionsHandler(svcCtx))
	c.POST("save/:id", tenantuserhandler.SaveSiteArticleCategoryHandler(svcCtx))
	c.PUT("archive/:id", tenantuserhandler.ArchiveSiteArticleCategoryHandler(svcCtx))
}
