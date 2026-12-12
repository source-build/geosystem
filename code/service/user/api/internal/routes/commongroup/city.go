package commongroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/commonhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CityGroup 城市公共接口
func CityGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("city")

	r.GET("open-list", commonhandler.OpenCityListHandler(svcCtx))
	r.GET("default", commonhandler.DefaultCityHandler(svcCtx))
}
