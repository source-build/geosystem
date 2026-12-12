package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// RoleInheritanceGroup 角色继承
func RoleInheritanceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("role-inheritance")
	r.GET("list", handler.RoleInheritanceListHandler(svcCtx))
	r.POST("", handler.AddRoleInheritanceHandler(svcCtx))
	r.DELETE("", handler.RemoveRoleInheritanceHandler(svcCtx))
}
