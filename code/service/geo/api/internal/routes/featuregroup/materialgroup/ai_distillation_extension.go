package materialgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/material"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func aiDistillationExtensionGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("ai-distillation-extension")

	r.POST("", modulehandler.AIDistillationExtensionHandler(svcCtx))
	r.GET("result", modulehandler.GetDistillationResultHandler(svcCtx))
}
