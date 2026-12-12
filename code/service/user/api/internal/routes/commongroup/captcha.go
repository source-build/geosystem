package commongroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/commonhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CaptchaGroup 登录滑块验证码接口。
func CaptchaGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("captcha")
	r.GET("enabled", commonhandler.LoginCaptchaEnabledHandler(svcCtx))
	r.POST("init", commonhandler.InitCaptchaHandler(svcCtx))
	r.POST("verify", commonhandler.VerifyCaptchaHandler(svcCtx))
}
