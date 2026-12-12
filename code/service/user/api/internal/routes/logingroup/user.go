package logingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/loginhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserLoginGroup 用户登录
func UserLoginGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user")

	r.GET("wx-mp-check", loginhandler.QueryUserMpLoginCheckHandler(svcCtx))
	r.GET("alipay-mp-check", loginhandler.QueryUserAlipayLoginCheckHandler(svcCtx))
	r.POST("wx-mp", loginhandler.UserWxMpLoginHandler(svcCtx))
	r.POST("alipay-mp", loginhandler.UserAlipayMpLoginHandler(svcCtx))
}
