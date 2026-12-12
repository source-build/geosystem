package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantUserGroup 租户普通用户路由
func TenantUserGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant-user")

	AccountGroup(r, svcCtx)
	PricingGroup(r, svcCtx)
	RedemptionCodeGroup(r, svcCtx)
	UserDeptGroup(r, svcCtx)
}
