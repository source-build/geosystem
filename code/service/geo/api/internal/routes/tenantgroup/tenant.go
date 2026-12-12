package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// TenantGroup 租户路由
func TenantGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant")
	submissionMediaGroup(r, svcCtx)
	submissionOptionGroup(r, svcCtx)
	accountPasswordGroup(r, svcCtx)
}
