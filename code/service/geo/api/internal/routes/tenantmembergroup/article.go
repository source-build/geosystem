package tenantmembergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenantmemberhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func articleGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("article")

	r.GET("/:id", tenantmemberhandler.GetArticleHandler(svcCtx))
}
