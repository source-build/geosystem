package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/aidiagnose"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func aiDiagnoseTaskGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("ai-diagnose-task")

	r.POST("add", aidiagnose.CreateAIDiagnoseTaskHandler(svcCtx))
	r.GET("latest-list", aidiagnose.LatestTaskListHandler(svcCtx))
	r.GET("report-list", aidiagnose.GetDiagnosisReportListHandler(svcCtx))
	r.GET("report-detail/:id", aidiagnose.GetDiagnosisReportDetailHandler(svcCtx))
	r.POST("optimize-report/unlock", aidiagnose.UnlockAIDiagnoseOptimizeReportHandler(svcCtx))
	r.GET("optimize-report/list", aidiagnose.GetAIDiagnoseOptimizeReportListHandler(svcCtx))
	r.GET("optimize-report/active", aidiagnose.GetActiveAIDiagnoseOptimizeReportHandler(svcCtx))
	r.GET("optimize-report/detail/:id", aidiagnose.GetAIDiagnoseOptimizeReportDetailHandler(svcCtx))
	r.PUT("cancel", aidiagnose.CancelAIDiagnoseTaskHandler(svcCtx))
	r.PUT("admin-cancel", aidiagnose.AdminCancelAIDiagnoseTaskHandler(svcCtx))
}
