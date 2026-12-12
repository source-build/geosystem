package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/specialdiagnosis"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func specialDiagnosisGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("special-diagnosis")

	r.GET("keywords", specialdiagnosis.KeywordsHandler(svcCtx))
	r.GET("pricing", specialdiagnosis.PricingHandler(svcCtx))
	specialDiagnosisTaskGroup(r, svcCtx)
}
