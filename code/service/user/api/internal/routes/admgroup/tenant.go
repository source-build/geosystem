package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantGroup 租户路由
func TenantGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant")

	r.GET("list", admhandler.TenantListHandler(svcCtx))
	r.GET("options", admhandler.TenantOptionsHandler(svcCtx))
	r.PUT("status/:tenant_id", admhandler.TenantStatusHandler(svcCtx))
	r.POST("", admhandler.AddTenantHandler(svcCtx))
	r.PUT(":tenant_id", admhandler.EditTenantHandler(svcCtx))
	r.DELETE(":tenant_id", admhandler.DelTenantHandler(svcCtx))
	r.GET(":tenant_id", admhandler.TenantDetailHandler(svcCtx))
}
