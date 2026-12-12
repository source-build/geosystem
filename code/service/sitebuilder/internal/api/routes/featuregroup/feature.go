package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

// FeatureGroup 功能路由
func FeatureGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	siteGroup(g, svcCtx)
	dashboardGroup(g, svcCtx)
}
