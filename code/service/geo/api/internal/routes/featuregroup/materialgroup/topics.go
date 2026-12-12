package materialgroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/material"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func topicsGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("topic")

	r.POST("", modulehandler.CreateTopicHandler(svcCtx))
	r.GET("by-ids", modulehandler.TopicByIdsHandler(svcCtx))
	r.GET("list", modulehandler.TopicListHandler(svcCtx))
	r.GET("options", modulehandler.TopicOptionsHandler(svcCtx))
	r.GET("/:id", modulehandler.GetTopicHandler(svcCtx))
	r.PUT("/:id", modulehandler.EditTopicHandler(svcCtx))
	r.DELETE("/:id", modulehandler.DeleteTopicHandler(svcCtx))
}
