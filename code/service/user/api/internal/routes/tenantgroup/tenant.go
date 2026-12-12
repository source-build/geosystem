package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantGroup 租户路由
func TenantGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant")

	UserGroup(r, svcCtx)
	AdminWxAuthGroup(r, svcCtx)
	DeptGroup(r, svcCtx)
	DeptMemberGroup(r, svcCtx)
	TenantUserGroup(r, svcCtx)
	TenantUserAccountGroup(r, svcCtx)
	AccountGroup(r, svcCtx)
	PricingGroup(r, svcCtx)
	RedemptionCodeGroup(r, svcCtx)
}
