package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// FileManageGroup 文件管理路由组
func FileManageGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("file-manage")

	r.GET("storage-overview", handler.GetStorageOverviewHandler(svcCtx))
	r.GET("list", handler.GetFileListHandler(svcCtx))
	r.GET("credential", handler.GetUploadCredentialHandler(svcCtx))
	r.POST("save", handler.SaveFileManageHandler(svcCtx))
	r.PUT("acl/:id", handler.UpdateFileManageACLHandler(svcCtx))
	r.DELETE("del/:id", handler.DeleteFileManageHandler(svcCtx))
	r.GET("directory/list", handler.GetDirectoryListHandler(svcCtx))
	r.GET("directory/tree", handler.GetDirectoryTreeHandler(svcCtx))
	r.POST("directory", handler.CreateDirectoryHandler(svcCtx))
	r.PUT("directory", handler.EditDirectoryHandler(svcCtx))
	r.DELETE("directory/:id", handler.DeleteDirectoryHandler(svcCtx))
}
