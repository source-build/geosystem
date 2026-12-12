package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// AdmGroup 管理端路由
func AdmGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("adm")

	TenantGroup(r, svcCtx)
	TenantAccountGroup(r, svcCtx)
	TenantPricingGroup(r, svcCtx)
	UserGroup(r, svcCtx)
	CityGroup(r, svcCtx)
	CityDataSourceGroup(r, svcCtx)
	AdminWxAuthGroup(r, svcCtx)
}
