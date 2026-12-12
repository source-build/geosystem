package usergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/userhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserInfoGroup 用户信息
func UserInfoGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user-info")

	r.PUT("", userhandler.UpdateUserInfoHandler(svcCtx))
	r.POST("upload-avatar", userhandler.UploadUserAvatarHandler(svcCtx))
	r.POST("upload-avatar-by-remoteUrl", userhandler.UploadUserAvatarByUrlHandler(svcCtx))
	r.DELETE("jwt", userhandler.DeleteUserJwtHandler(svcCtx))
	r.GET("auths", userhandler.GetUserAllAuthHandler(svcCtx))
}
