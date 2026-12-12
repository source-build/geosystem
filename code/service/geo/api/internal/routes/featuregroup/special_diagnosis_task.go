package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/specialdiagnosis"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func specialDiagnosisTaskGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tasks")

	r.POST("", specialdiagnosis.CreateHandler(svcCtx))
	r.GET("", specialdiagnosis.ListHandler(svcCtx))
	r.GET(":id", specialdiagnosis.DetailHandler(svcCtx))
	r.GET(":id/words/:word_id", specialdiagnosis.WordHandler(svcCtx))
}
