package usergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/userhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// LogoutGroup 退出登录
func LogoutGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("logout")

	r.POST("", userhandler.LogoutHandler(svcCtx))
}
