package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CommonTenantGroup 公共租户路由
func CommonTenantGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant")

	r.GET("options", tenanthandler.TenantOptionsHandler(svcCtx))
}
