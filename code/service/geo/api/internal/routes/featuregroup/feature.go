package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/routes/featuregroup/creationgroup"
	"sourcebuild.cn/code/microservices/geo/api/internal/routes/featuregroup/materialgroup"
	"sourcebuild.cn/code/microservices/geo/api/internal/routes/featuregroup/mediareleasegroup"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// FeatureGroup 功能路由
func FeatureGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	specialDiagnosisGroup(g, svcCtx)
	seoDiagnoseGroup(g, svcCtx)
	aiDiagnoseTaskGroup(g, svcCtx)
	dashboardGroup(g, svcCtx)
	materialgroup.Register(g.Group("material"), svcCtx)
	creationgroup.Register(g.Group("creation"), svcCtx)
	mediareleasegroup.Register(g.Group("media-release"), svcCtx)
}
