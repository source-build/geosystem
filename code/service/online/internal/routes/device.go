package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/online/internal/handler/devicehandler"
	"sourcebuild.cn/code/microservices/online/internal/middleware"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

func DeviceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("device")

	r.GET("list", devicehandler.ListDeviceHandler(svcCtx))
	r.GET("/:id", devicehandler.GetDeviceHandler(svcCtx))
	r.POST("", devicehandler.CreateDeviceHandler(svcCtx))
	r.PUT("/:id", devicehandler.UpdateDeviceHandler(svcCtx))
	r.DELETE("/:id", devicehandler.DeleteDeviceHandler(svcCtx))
	r.DELETE("/:id/window/:window_id", devicehandler.DeleteWindowHandler(svcCtx))
	r.PUT("/:id/bind", devicehandler.BindDeviceHandler(svcCtx))
	r.PUT("/:id/unbind", devicehandler.UnbindDeviceHandler(svcCtx))
	r.GET("ai-window-count", devicehandler.GetDeviceAIWindowCountHandler(svcCtx))

	ws := r.Group("", middleware.DeviceOnline())
	{
		ws.GET("window-list", devicehandler.GetWindowListHandler(svcCtx))
		ws.POST(":device_code/window", devicehandler.CreateWindowHandler(svcCtx))
		ws.GET("window-detail", devicehandler.GetWindowDetailHandler(svcCtx))
		ws.PUT("window-special-diagnosis", devicehandler.SetWindowSpecialDiagnosisHandler(svcCtx))
		ws.PUT("window-proxy", devicehandler.SetWindowProxyHandler(svcCtx))
		ws.PUT("window-restart", devicehandler.RestartWindowHandler(svcCtx))
		ws.GET("window-data", devicehandler.GetWindowDataHandler(svcCtx))
		ws.PUT("app-restart", devicehandler.RestartAppHandler(svcCtx))
	}
}
