package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// SystemRoleGrp 系统角色组
func SystemRoleGrp(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("system-role-group")
	r.GET("list", handler.SystemRoleGroupListHandler(svcCtx))
	r.POST("", handler.CreateSystemRoleGroupHandler(svcCtx))
	r.PUT(":id", handler.UpdateSystemRoleGroupHandler(svcCtx))
	r.DELETE(":id", handler.DeleteSystemRoleGroupHandler(svcCtx))
}
