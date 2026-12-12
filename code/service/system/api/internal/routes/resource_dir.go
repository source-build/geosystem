package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// ResourceDirGroup 资源目录
func ResourceDirGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("resource-dir")

	r.GET("static-access-key", handler.QueryStaticResourceHandler(svcCtx))
	r.GET("static-upload-access-key", handler.QueryStaticResourceUploadHandler(svcCtx))
}
