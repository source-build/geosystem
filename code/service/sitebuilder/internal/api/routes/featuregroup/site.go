package featuregroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func siteGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("site")
	analyticsGroup(r, svcCtx)
}
