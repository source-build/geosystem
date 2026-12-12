package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/featurehandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func templateItemGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("item/:id")
	r.PUT("", featurehandler.EditSiteTemplateHandler(svcCtx, true))
	r.PUT("status", featurehandler.SiteTemplateStatusHandler(svcCtx, true))
	r.DELETE("", featurehandler.DeleteSiteTemplateHandler(svcCtx, true))
}
