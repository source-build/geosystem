package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionMediaGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-media")

	r.GET("list", modulehandler.SubmissionMediaListHandler(svcCtx))
	r.POST("submit", modulehandler.SubmitSubmissionMediaHandler(svcCtx))
}
