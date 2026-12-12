package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// ApiResourceGroup API资源
func ApiResourceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("api-resource")

	r.GET("list", handler.ApiResourceListHandler(svcCtx))
}
