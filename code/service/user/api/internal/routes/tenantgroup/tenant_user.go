package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantUserGroup 租户普通用户
func TenantUserGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant-user")

	r.POST("create", tenanthandler.CreateTenantUserHandler(svcCtx))
	r.PUT("/:user_id", tenanthandler.EditTenantUserHandler(svcCtx))
	r.DELETE("/:user_id", tenanthandler.DelTenantUserHandler(svcCtx))
	r.GET("list", tenanthandler.TenantUserListHandler(svcCtx))
	r.PUT("ban", tenanthandler.BanTenantUserHandler(svcCtx))
	r.PUT("unban", tenanthandler.UnbanTenantUserHandler(svcCtx))
	r.PUT("force-logout", tenanthandler.ForceLogoutTenantUserHandler(svcCtx))
}
