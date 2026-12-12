package materialgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/material"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func knowledgeBaseGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("knowledge-base")

	r.POST("", modulehandler.CreateKnowledgeBaseHandler(svcCtx))
	r.GET("list", modulehandler.KnowledgeBaseListHandler(svcCtx))
	r.GET("options", modulehandler.KnowledgeBaseOptionsHandler(svcCtx))
	r.GET("/:id", modulehandler.GetKnowledgeBaseHandler(svcCtx))
	r.PUT("/:id", modulehandler.EditKnowledgeBaseHandler(svcCtx))
	r.DELETE("/:id", modulehandler.DeleteKnowledgeBaseHandler(svcCtx))
}
