package utilsgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/utilshandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CommonUtilsGroup 公共工具路由
func CommonUtilsGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("utils")

	r.GET("ip-location", utilshandler.QueryIpLocationHandler(svcCtx))
}
