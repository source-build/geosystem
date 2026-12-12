package tenantmembergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenantmemberhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionOptionGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-option")

	r.GET("options", tenantmemberhandler.SubmissionOptionOptionsHandler(svcCtx))
}
