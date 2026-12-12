package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// PricingGroup 租户定价路由
func PricingGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("pricing")

	r.PUT("update", tenanthandler.UpdateTenantPricingHandler(svcCtx))
	r.GET("info", tenanthandler.TenantPricingInfoHandler(svcCtx))
	r.GET("system", tenanthandler.SystemPricingInfoHandler(svcCtx))
}
