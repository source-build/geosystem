package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/seodiagnose"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func seoDiagnoseTaskGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("task")
	r.POST("create", seodiagnose.CreateHandler(svcCtx))
	r.GET("list", seodiagnose.ListHandler(svcCtx))
	r.GET("detail/:id", seodiagnose.DetailHandler(svcCtx))
}
