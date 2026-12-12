package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// ResourceMappingGroup 资源映射
func ResourceMappingGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("resource-mapping")
	r.GET("list", handler.ResourceMappingListHandler(svcCtx))
	r.GET("dir-list", handler.ResourceMappingDirListHandler(svcCtx))
	r.GET("options", handler.ResourceMappingOptionsHandler(svcCtx))
	r.GET("page", handler.ResourceMappingPageHandler(svcCtx))
	r.POST("", handler.AddResourceMappingHandler(svcCtx))
	r.POST("dir", handler.AddResourceMappingDirHandler(svcCtx))
	r.POST("sync", handler.SyncResourceMappingsHandler(svcCtx))
	r.PUT(":id", handler.EditResourceMappingHandler(svcCtx))
	r.DELETE(":id", handler.DelResourceMappingHandler(svcCtx))
}
