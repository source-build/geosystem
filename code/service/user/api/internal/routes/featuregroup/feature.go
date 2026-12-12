package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/routes/featuregroup/materialgroup"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func FeatureGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	PricingGroup(g, svcCtx)
	DashboardGroup(g, svcCtx)
	materialgroup.UserCloudGroup(g.Group("material"), svcCtx)
}
