package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionOptionGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-option")

	r.GET("options", modulehandler.SubmissionOptionOptionsHandler(svcCtx))
}
