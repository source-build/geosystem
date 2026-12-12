package tenantmembergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenantmemberhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionMediaGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-media")

	r.GET("list", tenantmemberhandler.SubmissionMediaListHandler(svcCtx))
}
