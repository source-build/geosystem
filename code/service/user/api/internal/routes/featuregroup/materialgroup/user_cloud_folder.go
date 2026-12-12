package materialgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserCloudFolderGroup 用户云空间文件夹路由
func UserCloudFolderGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("folder")

	r.GET("list", tenantuserhandler.UserCloudFolderListHandler(svcCtx))
	r.GET("tree", tenantuserhandler.UserCloudFolderTreeHandler(svcCtx))
	r.POST("", tenantuserhandler.CreateUserCloudFolderHandler(svcCtx))
	r.PUT("/:id", tenantuserhandler.EditUserCloudFolderHandler(svcCtx))
	r.DELETE("/:id", tenantuserhandler.DeleteUserCloudFolderHandler(svcCtx))

	r.POST("activate", tenantuserhandler.ActivateCloudStorageHandler(svcCtx))
	r.GET("expansion-package", tenantuserhandler.CloudStorageExpansionPackageHandler(svcCtx))
}
