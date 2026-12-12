package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// DeptMemberGroup 部门成员
func DeptMemberGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("dept-member")

	r.GET("list", tenanthandler.DeptMemberListHandler(svcCtx))
	r.POST("", tenanthandler.AddDeptMemberHandler(svcCtx))
	r.PUT("/:id", tenanthandler.EditDeptMemberHandler(svcCtx))
	r.DELETE("/:id", tenanthandler.DelDeptMemberHandler(svcCtx))
	r.PUT("grant-role", tenanthandler.GrantUserRoleHandler(svcCtx))
	r.PUT("revoke-role", tenanthandler.RevokeUserRoleHandler(svcCtx))
	r.PUT("ban", tenanthandler.BanAccountHandler(svcCtx))
	r.PUT("unban", tenanthandler.UnbanAccountHandler(svcCtx))
}
