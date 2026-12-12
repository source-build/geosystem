package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// SystemMenuRoleGroup 角色菜单
func SystemMenuRoleGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("system-menu-role")

	r.GET("role-menus/:id", handler.QueryRoleMenuLogic(svcCtx))
	r.POST("add", handler.AddMenuRoleAuthHandler(svcCtx))
	r.DELETE("del", handler.DelMenuRoleAuthHandler(svcCtx))
}
