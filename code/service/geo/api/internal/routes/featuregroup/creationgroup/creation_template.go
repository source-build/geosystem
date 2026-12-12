package creationgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func creationTemplateGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("creation-template")

	r.POST("", modulehandler.CreateCreationTemplateHandler(svcCtx))
	r.PUT("/:id", modulehandler.EditCreationTemplateHandler(svcCtx))
	r.DELETE("/:id", modulehandler.DeleteCreationTemplateHandler(svcCtx))
	r.POST("batch/delete", modulehandler.DeleteCreationTemplateBatchHandler(svcCtx))
	r.GET("/:id", modulehandler.GetCreationTemplateHandler(svcCtx))
	r.GET("list", modulehandler.CreationTemplateListHandler(svcCtx))
	r.GET("options", modulehandler.CreationTemplateOptionsHandler(svcCtx))
}
