package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/adminhandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func refinementGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("refinement")

	r.GET("review/list", adminhandler.ListRefinementReviewHandler(svcCtx))
	r.POST("review/call/:id", adminhandler.ReviewRefinementCallHandler(svcCtx))
}
