package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionSingleMediaOrderGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-single-media-order")

	r.GET("list", modulehandler.SubmissionSingleMediaOrderListHandler(svcCtx))
}
