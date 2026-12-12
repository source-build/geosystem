package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserGroup 用户路由
func UserGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user")

	r.GET("list", tenanthandler.QueryUserListHandler(svcCtx))
	r.GET("status-count", tenanthandler.GetUserStatusCountHandler(svcCtx))
	r.GET("platform-type-count", tenanthandler.GetUserPlatformTypeCountHandler(svcCtx))
	r.GET("unbound-list", tenanthandler.UnboundUserListHandler(svcCtx))
	r.GET("login-record-list", tenanthandler.QueryLoginRecordListHandler(svcCtx))
}
