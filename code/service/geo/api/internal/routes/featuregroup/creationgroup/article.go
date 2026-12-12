package creationgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func articleGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("article")

	r.POST("", modulehandler.CreateArticleHandler(svcCtx))
	r.PUT("/:id", modulehandler.EditArticleHandler(svcCtx))
	r.DELETE("/:id", modulehandler.DeleteArticleHandler(svcCtx))
	r.GET("/:id", modulehandler.GetArticleHandler(svcCtx))
	r.GET("list", modulehandler.ArticleListHandler(svcCtx))
}
