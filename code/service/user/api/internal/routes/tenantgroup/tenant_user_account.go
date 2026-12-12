package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantUserAccountGroup 租户用户账户路由
func TenantUserAccountGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user-account")

	r.GET("list", tenanthandler.TenantUserAccountListHandler(svcCtx))
	r.GET("record-list", tenanthandler.TenantUserAccountRecordListHandler(svcCtx))
	r.POST("recharge", tenanthandler.RechargeTenantUserAccountHandler(svcCtx))
}
