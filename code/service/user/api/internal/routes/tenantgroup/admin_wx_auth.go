package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// AdminWxAuthGroup 管理员微信授权路由
func AdminWxAuthGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("admin-wx-auth")

	r.POST("bind/qrcode", tenanthandler.CreateAdminWxAuthQrcodeHandler(svcCtx))
	r.GET("is-bind", tenanthandler.CheckAdminWxAuthBindHandler(svcCtx))
}
