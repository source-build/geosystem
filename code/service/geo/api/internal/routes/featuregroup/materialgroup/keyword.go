package materialgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/material"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func keywordGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("keyword")

	r.POST("", modulehandler.CreateKeywordHandler(svcCtx))
	r.PUT("/:id", modulehandler.EditKeywordHandler(svcCtx))
	r.PATCH("/:id/status", modulehandler.UpdateKeywordStatusHandler(svcCtx))
	r.DELETE("/:id", modulehandler.DeleteKeywordHandler(svcCtx))
	r.GET("/:id", modulehandler.GetKeywordHandler(svcCtx))
	r.GET("list", modulehandler.KeywordListHandler(svcCtx))
	r.GET("options", modulehandler.KeywordOptionsHandler(svcCtx))
}
