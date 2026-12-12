package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionMediaGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-media")

	r.POST("", tenanthandler.CreateSubmissionMediaHandler(svcCtx))
	r.POST("sync", tenanthandler.SyncSubmissionMediaHandler(svcCtx))
	r.PUT("/:id", tenanthandler.EditSubmissionMediaHandler(svcCtx))
	r.PUT("/:id/status", tenanthandler.ToggleSubmissionMediaStatusHandler(svcCtx))
	r.PUT("batch/status", tenanthandler.BatchUpdateSubmissionMediaStatusHandler(svcCtx))
	r.DELETE("/:id", tenanthandler.DeleteSubmissionMediaHandler(svcCtx))
	r.GET("/:id", tenanthandler.GetSubmissionMediaHandler(svcCtx))
	r.GET("list", tenanthandler.SubmissionMediaListHandler(svcCtx))
	r.GET("template/list", tenanthandler.SubmissionMediaTemplateListHandler(svcCtx))
}
