package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func smartPublishTaskGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("smart-publish-task")

	r.POST("", modulehandler.CreateSmartPublishTaskHandler(svcCtx))
	r.GET("list", modulehandler.SmartPublishTaskListHandler(svcCtx))
	r.GET("detail/:id", modulehandler.SmartPublishTaskDetailHandler(svcCtx))
	r.POST("cancel/:id", modulehandler.CancelSmartPublishTaskHandler(svcCtx))
}
