package logingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// LoginGroup 登录
func LoginGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("login")

	TenantLoginGroup(r, svcCtx)
	UserLoginGroup(r, svcCtx)
	RootAdminLoginGroup(r, svcCtx)
}
