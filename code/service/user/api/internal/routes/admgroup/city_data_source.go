package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CityDataSourceGroup 城市数据源
func CityDataSourceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("city-data-source")

	r.GET("list/:name", admhandler.QueryCityListByNameHandler(svcCtx))
	r.GET("bycode/:code", admhandler.QueryCityChildByCodeHandler(svcCtx))
	r.GET("children-list/:code", admhandler.QueryCityChildrenHandler(svcCtx))
}
