package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/adminhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionOptionGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-option")

	r.POST("", adminhandler.CreateSubmissionOptionHandler(svcCtx))
	r.PUT("/:id", adminhandler.EditSubmissionOptionHandler(svcCtx))
	r.DELETE("/:id", adminhandler.DeleteSubmissionOptionHandler(svcCtx))
	r.GET("/:id", adminhandler.GetSubmissionOptionHandler(svcCtx))
	r.GET("list", adminhandler.SubmissionOptionListHandler(svcCtx))
	r.GET("all", adminhandler.SubmissionOptionAllHandler(svcCtx))
}
