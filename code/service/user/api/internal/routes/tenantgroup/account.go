package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// AccountGroup 租户账户路由
func AccountGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("account")

	r.GET("info", tenanthandler.AccountInfoHandler(svcCtx))
	r.GET("record-list", tenanthandler.AccountRecordListHandler(svcCtx))
}
