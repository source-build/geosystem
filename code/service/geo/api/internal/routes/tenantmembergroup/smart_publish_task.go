package tenantmembergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenantmemberhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func smartPublishTaskGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("smart-publish-task")

	r.GET("active", tenantmemberhandler.ActiveSmartPublishTaskListHandler(svcCtx))
	r.GET("mine", tenantmemberhandler.MineSmartPublishTaskListHandler(svcCtx))
	r.POST("claim/:id", tenantmemberhandler.ClaimSmartPublishTaskHandler(svcCtx))
	r.POST("release/:id", tenantmemberhandler.ReleaseSmartPublishTaskHandler(svcCtx))
	r.GET("pool/:id", tenantmemberhandler.SmartPublishTaskPoolHandler(svcCtx))
	r.POST("publish/:id", tenantmemberhandler.PublishSmartPublishTaskItemHandler(svcCtx))
	r.GET("items/:id", tenantmemberhandler.SmartPublishTaskItemListHandler(svcCtx))
}
