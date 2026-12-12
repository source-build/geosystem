package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/adminhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionMediaGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-media")

	r.POST("", adminhandler.CreateSubmissionMediaHandler(svcCtx))
	r.PUT("/:id", adminhandler.EditSubmissionMediaHandler(svcCtx))
	r.PUT("/:id/status", adminhandler.ToggleSubmissionMediaStatusHandler(svcCtx))
	r.PUT("batch/status", adminhandler.BatchUpdateSubmissionMediaStatusHandler(svcCtx))
	r.DELETE("/:id", adminhandler.DeleteSubmissionMediaHandler(svcCtx))
	r.GET("/:id", adminhandler.GetSubmissionMediaHandler(svcCtx))
	r.GET("list", adminhandler.SubmissionMediaListHandler(svcCtx))
	r.GET("check", adminhandler.CheckSubmissionMediaNameHandler(svcCtx))
}
