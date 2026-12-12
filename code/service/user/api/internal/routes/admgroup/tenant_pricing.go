package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantPricingGroup 租户定价路由
func TenantPricingGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant-pricing")

	r.PUT("sync", admhandler.SyncTenantPricingHandler(svcCtx))
}
