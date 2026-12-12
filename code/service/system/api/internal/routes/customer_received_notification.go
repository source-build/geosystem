package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// CustomerNotificationGroup 客户通知路由
func CustomerNotificationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("customer")
	customerReceivedNotificationGroup(r, svcCtx)
}

func customerReceivedNotificationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("notification")
	r.GET("unread", handler.CustomerNotificationUnreadHandler(svcCtx))
	r.GET("list", handler.CustomerReceivedNotificationListHandler(svcCtx))
	r.GET("detail/:id", handler.CustomerNotificationDetailHandler(svcCtx))
	r.GET("banner", handler.CustomerNotificationBannerHandler(svcCtx))
}

// ReceiveCustomerNotificationGroup 公开客户通知接收路由
func ReceiveCustomerNotificationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("update")
	r.POST("receive", handler.ReceiveCustomerNotificationHandler(svcCtx))
}
