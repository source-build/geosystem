package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/featurehandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func templateItemGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("item/:id")
	r.PUT("", featurehandler.EditSiteTemplateHandler(svcCtx, false))
	r.PUT("status", featurehandler.SiteTemplateStatusHandler(svcCtx, false))
	r.DELETE("", featurehandler.DeleteSiteTemplateHandler(svcCtx, false))
	r.PUT("like", featurehandler.ReactSiteTemplateHandler(svcCtx, "like", true))
	r.DELETE("like", featurehandler.ReactSiteTemplateHandler(svcCtx, "like", false))
	r.PUT("favorite", featurehandler.ReactSiteTemplateHandler(svcCtx, "favorite", true))
	r.DELETE("favorite", featurehandler.ReactSiteTemplateHandler(svcCtx, "favorite", false))
	r.POST("use", featurehandler.UseSiteTemplateHandler(svcCtx))
}
