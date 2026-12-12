package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantAccountGroup 租户账户路由
func TenantAccountGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant-account")

	r.GET("list", admhandler.TenantAccountListHandler(svcCtx))
	r.PUT("balance", admhandler.UpdateTenantBalanceHandler(svcCtx))
}
