package tenantmembergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// TenantMemberGroup 租户成员路由（租户管理人员如市场人员）
func TenantMemberGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant-member")

	submissionOptionGroup(r, svcCtx)
	submissionMediaGroup(r, svcCtx)
	submissionSingleMediaOrderGroup(r, svcCtx)
	smartPublishTaskGroup(r, svcCtx)
	articleGroup(r, svcCtx)
}
