package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// SystemRoleGroup 系统角色
func SystemRoleGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("system-role")
	r.GET("fixed-roles", handler.FixedRolesHandler(svcCtx))
	r.GET("list", handler.SystemRoleListHandler(svcCtx))
	r.GET("tree", handler.SystemRoleTreeHandler(svcCtx))
	r.GET("options", handler.SystemRoleOptionsHandler(svcCtx))
	r.GET("permissions", handler.SystemRolePermissionsHandler(svcCtx))
	r.POST("assign-permissions", handler.SystemRoleAssignPermissionsHandler(svcCtx))
	r.POST("remove-permissions", handler.SystemRoleRemovePermissionsHandler(svcCtx))
	r.POST("", handler.CreateSystemRoleHandler(svcCtx))
	r.PUT(":id", handler.UpdateSystemRoleHandler(svcCtx))
	r.DELETE(":id", handler.DeleteSystemRoleHandler(svcCtx))
}
