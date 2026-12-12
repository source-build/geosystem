package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/featurehandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// PricingGroup 定价功能路由
func PricingGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("pricing")

	r.GET("info", featurehandler.PricingInfoHandler(svcCtx))
}
