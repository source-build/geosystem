package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// AdminWxAuthGroup 管理员微信授权路由
func AdminWxAuthGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("admin-wx-auth")

	r.POST("bind/root-qrcode", admhandler.CreateRootAdminWxAuthQrcodeHandler(svcCtx))
	r.POST("bind/qrcode", admhandler.CreateAdminWxAuthQrcodeHandler(svcCtx))
	r.GET("is-bind/root", admhandler.CheckRootAdminWxAuthBindHandler(svcCtx))
	r.GET("admin-list", admhandler.QueryAdminWxAuthListHandler(svcCtx))
	r.PUT("confirm/:id", admhandler.ConfirmAdminWxAuthHandler(svcCtx))
	r.DELETE("delete/:id", admhandler.DeleteAdminWxAuthHandler(svcCtx))
}
