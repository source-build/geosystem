package usergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserGroup 用户
func UserGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user")

	UserInfoGroup(r, svcCtx)
	LogoutGroup(r, svcCtx)
}
