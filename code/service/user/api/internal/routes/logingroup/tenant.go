package logingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/loginhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// TenantLoginGroup 租户登录
func TenantLoginGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("tenant")

	r.POST("", loginhandler.TenantLoginHandler(svcCtx))
	r.GET("wx-qrcode", loginhandler.GetTenantAdminWxAuthLoginQrCodeHandler(svcCtx))
	r.GET("wx-qrcode-check/:id", loginhandler.CheckTenantLoginWxQrCodeStatusHandler(svcCtx))
	r.POST("wx-qrcode/:id", loginhandler.TenantWxQrCodeLoginHandler(svcCtx))
}
