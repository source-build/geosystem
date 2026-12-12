package logingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/loginhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// RootAdminLoginGroup 超级管理员登录
func RootAdminLoginGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("admin")

	r.POST("", loginhandler.AdmLoginHandler(svcCtx))
	r.GET("wx-qrcode", loginhandler.GetRootAdminWxAuthLoginQrCodeHandler(svcCtx))
	r.GET("wx-qrcode-check/:id", loginhandler.CheckRootLoginWxQrCodeStatusHandler(svcCtx))
	r.POST("wx-qrcode/:id", loginhandler.RootAdminWxQrCodeLoginHandler(svcCtx))
}
