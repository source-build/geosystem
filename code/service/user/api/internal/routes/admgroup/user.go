package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserGroup 用户路由
func UserGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user")

	r.GET("list", admhandler.QueryUserListHandler(svcCtx))
	r.GET("status-count", admhandler.GetUserStatusCountHandler(svcCtx))
	r.GET("platform-type-count", admhandler.GetUserPlatformTypeCountHandler(svcCtx))
	r.GET("login-record-list", admhandler.QueryLoginRecordListHandler(svcCtx))
	r.GET("batch-info", admhandler.BatchUserInfoHandler(svcCtx))
	r.GET("search", admhandler.SearchUserHandler(svcCtx))
}
