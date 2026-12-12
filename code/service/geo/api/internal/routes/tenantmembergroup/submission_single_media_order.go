package tenantmembergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenantmemberhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func submissionSingleMediaOrderGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("submission-single-media-order")

	r.GET("list", tenantmemberhandler.SubmissionSingleMediaOrderListHandler(svcCtx))
	r.POST("claim/:id", tenantmemberhandler.ClaimSubmissionSingleMediaOrderHandler(svcCtx))
	r.POST("publish", tenantmemberhandler.PublishSubmissionSingleMediaOrderItemHandler(svcCtx))
	r.POST("refund/:id", tenantmemberhandler.RefundSubmissionSingleMediaOrderHandler(svcCtx))
	r.POST("refund-item", tenantmemberhandler.RefundSubmissionSingleMediaOrderItemHandler(svcCtx))
	r.GET("user-info/:id", tenantmemberhandler.GetOrderSubmitterHandler(svcCtx))
	r.GET("counts", tenantmemberhandler.CountSubmissionSingleMediaOrderHandler(svcCtx))
	r.GET("performance", tenantmemberhandler.SubmissionSingleMediaOrderPerformanceHandler(svcCtx))
}
