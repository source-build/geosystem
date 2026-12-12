package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/featurehandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func templateGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("template")
	r.GET("list", featurehandler.SiteTemplateListHandler(svcCtx, true, "admin"))
	r.GET("detail/:id", featurehandler.SiteTemplateDetailHandler(svcCtx, true))
	r.POST("share", featurehandler.ShareSiteTemplateHandler(svcCtx, true))
	r.POST("import-defaults", featurehandler.ImportDefaultSiteTemplatesHandler(svcCtx))
	templateItemGroup(r, svcCtx)
}
