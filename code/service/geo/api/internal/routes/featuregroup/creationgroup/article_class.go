package creationgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func articleClassGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("article-class")

	r.POST("", modulehandler.CreateArticleClassHandler(svcCtx))
	r.PUT("/:id", modulehandler.EditArticleClassHandler(svcCtx))
	r.DELETE("/:id", modulehandler.DeleteArticleClassHandler(svcCtx))
	r.GET("/:id", modulehandler.GetArticleClassHandler(svcCtx))
	r.GET("list", modulehandler.ArticleClassListHandler(svcCtx))
	r.GET("options", modulehandler.ArticleClassOptionsHandler(svcCtx))
}
