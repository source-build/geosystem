package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// SystemMenuGroup 系统菜单
func SystemMenuGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("system-menu")

	r.GET("menu-all", handler.AllMenuListHandler(svcCtx))
	r.GET("user-menus", handler.QueryUserMenuListHandler(svcCtx))
	r.POST("menu", handler.AddMenuHandler(svcCtx))
	r.PUT("menu/:id", handler.EditMenuHandler(svcCtx))
	r.DELETE("menu/:id", handler.DelMenuHandler(svcCtx))
	r.PATCH("menu/:id/number", handler.UpdateMenuNumberHandler(svcCtx))
	r.GET("user-buttons", handler.QueryUserButtonPermissionsHandler(svcCtx))
}
