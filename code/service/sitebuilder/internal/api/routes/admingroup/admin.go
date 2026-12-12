package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

// AdminGroup 超管路由(站点优化账务核账)
func AdminGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("admin")

	refinementGroup(r, svcCtx)
	templateGroup(r, svcCtx)
}
