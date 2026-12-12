package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// UpdateNotificationReadGroup 客户通知查看回报路由
func UpdateNotificationReadGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("update")
	r.POST("read", handler.ReportUpdateNotificationReadHandler(svcCtx))
	r.POST("verify-config", handler.VerifyUpdateNotificationConfigHandler(svcCtx))
}
