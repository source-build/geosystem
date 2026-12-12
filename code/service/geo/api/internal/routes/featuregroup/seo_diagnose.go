package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/seodiagnose"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func seoDiagnoseGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("seo-diagnose")
	r.GET("options", seodiagnose.OptionsHandler(svcCtx))
	seoDiagnoseTaskGroup(r, svcCtx)
}
