package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// CustomerNotificationPublisherGroup 客户通知发布管理路由
func CustomerNotificationPublisherGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("notification-publisher")
	customerNotificationGroup(r, svcCtx)
	customerNotificationDeliveryGroup(r, svcCtx)
}

func customerNotificationGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("notification")
	r.POST("create", handler.CreateCustomerNotificationHandler(svcCtx))
	r.GET("list", handler.CustomerNotificationListHandler(svcCtx))
	r.GET("detail/:id", handler.GetCustomerNotificationHandler(svcCtx))
	r.PUT("edit/:id", handler.EditCustomerNotificationHandler(svcCtx))
	r.POST("publish/:id", handler.PublishCustomerNotificationHandler(svcCtx))
	r.POST("assist", handler.AssistCustomerNotificationWritingHandler(svcCtx))
	r.GET("assist/task/:task_id", handler.AssistCustomerNotificationTaskHandler(svcCtx))
}

func customerNotificationDeliveryGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("delivery")
	r.GET("list/:id", handler.CustomerNotificationDeliveryListHandler(svcCtx))
	r.POST("retry/:id", handler.RetryCustomerNotificationDeliveryHandler(svcCtx))
}
