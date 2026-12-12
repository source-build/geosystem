package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func accountPasswordGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("account-password")

	r.GET("list", tenanthandler.AccountPasswordListHandler(svcCtx))
	r.GET("/:id", tenanthandler.GetAccountPasswordHandler(svcCtx))
	r.POST("", tenanthandler.CreateAccountPasswordHandler(svcCtx))
	r.PUT("/:id", tenanthandler.EditAccountPasswordHandler(svcCtx))
	r.DELETE("/:id", tenanthandler.DeleteAccountPasswordHandler(svcCtx))
}
