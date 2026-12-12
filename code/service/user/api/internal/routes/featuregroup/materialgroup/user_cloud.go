package materialgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserCloudGroup 用户云空间路由
func UserCloudGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	cloud := g.Group("cloud")

	cloud.GET("space", tenantuserhandler.UserCloudSpaceHandler(svcCtx))
	UserCloudFolderGroup(cloud, svcCtx)
	UserCloudFileGroup(cloud, svcCtx)
}
