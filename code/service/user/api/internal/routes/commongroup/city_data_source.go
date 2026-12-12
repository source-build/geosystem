package commongroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/commonhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CityDataSourceGroup 城市数据源
func CityDataSourceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("city-data-source")

	r.GET("by-citycode/:code", commonhandler.QueryCityByCityCodeHandler(svcCtx))
}
