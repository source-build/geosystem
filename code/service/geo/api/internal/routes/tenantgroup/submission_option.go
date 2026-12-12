package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionOptionGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-option")

	r.GET("options", tenanthandler.SubmissionOptionOptionsHandler(svcCtx))
}
