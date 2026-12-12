package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// DesktopUpdateAdminGroup 使用系统网关的后台登录和 RBAC。
func DesktopUpdateAdminGroup(g *gin.RouterGroup, ctx *svc.ServiceContext) {
	r := g.Group("desktop-updates")
	r.GET("releases", handler.DesktopReleaseListHandler(ctx))
	r.POST("releases", handler.DesktopReleasePublishHandler(ctx))
	r.POST("uploads", handler.DesktopUploadHandler(ctx))
	r.GET("releases/:id/devices", handler.DesktopDeviceListHandler(ctx, true))
	r.GET("devices", handler.DesktopDeviceListHandler(ctx, false))
	r.POST("devices", handler.DesktopDeviceRegisterHandler(ctx))
	r.POST("devices/:id/rotate-token", handler.DesktopDeviceRotateHandler(ctx))
}

// DesktopUpdateSubscriptionGroup 使用独立设备凭据，无需客户站点参与。
func DesktopUpdateSubscriptionGroup(g *gin.RouterGroup, ctx *svc.ServiceContext) {
	r := g.Group("desktop-updates")
	r.POST("poll", handler.DesktopPollHandler(ctx))
	r.POST("report", handler.DesktopReportHandler(ctx))
	r.GET("feed/:id/:file", handler.DesktopAssetHandler(ctx))
}
