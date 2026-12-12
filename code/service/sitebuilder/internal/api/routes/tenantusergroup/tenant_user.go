package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

// TenantUserGroup 租户用户路由
func TenantUserGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant-user")

	siteGroup(r, svcCtx)
	templateGroup(r, svcCtx)
}
