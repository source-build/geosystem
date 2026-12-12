package pushgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// PushGroup 外部推送路由组
func PushGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("push")

	wechatJsapiEventGroup(r, svcCtx)
}
