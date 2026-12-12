package materialgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserCloudFileGroup 用户云空间文件路由
func UserCloudFileGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("file")

	r.GET("credential", tenantuserhandler.GetUserCloudUploadCredentialHandler(svcCtx))
	r.POST("save", tenantuserhandler.SaveUserCloudFileHandler(svcCtx))
	r.GET("list", tenantuserhandler.UserCloudFileListHandler(svcCtx))
	r.DELETE("/:id", tenantuserhandler.DeleteUserCloudFileHandler(svcCtx))
}
