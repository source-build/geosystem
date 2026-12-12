package creationgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func aiCreationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("ai-creation")

	r.POST("task", modulehandler.CreateAICreationTaskHandler(svcCtx))
	r.GET("task/list", modulehandler.CreationTaskListHandler(svcCtx))
	r.GET("task/options", modulehandler.CreationTaskOptionsHandler(svcCtx))
	r.GET("pricing", modulehandler.CreationPricingHandler(svcCtx))
}
