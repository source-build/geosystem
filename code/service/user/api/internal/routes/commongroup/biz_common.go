package commongroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// BizCommonGroup 业务公共接口
func BizCommonGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("biz")

	CityGroup(r, svcCtx)
	CityDataSourceGroup(r, svcCtx)
}
