package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/featurehandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func templateGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("template")
	r.GET("list", featurehandler.SiteTemplateListHandler(svcCtx, false, "public"))
	r.GET("mine", featurehandler.SiteTemplateListHandler(svcCtx, false, "mine"))
	r.GET("favorites", featurehandler.SiteTemplateListHandler(svcCtx, false, "favorites"))
	r.GET("detail/:id", featurehandler.SiteTemplateDetailHandler(svcCtx, false))
	r.POST("share", featurehandler.ShareSiteTemplateHandler(svcCtx, false))
	templateItemGroup(r, svcCtx)
}
