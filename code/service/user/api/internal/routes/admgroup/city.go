package admgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/admhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// CityGroup 城市管理
func CityGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("city")

	r.GET("list", admhandler.CityListHandler(svcCtx))
	r.GET("detail/:id", admhandler.CityDetailHandler(svcCtx))
	r.POST("", admhandler.CityAddHandler(svcCtx))
	r.PUT("", admhandler.CityEditHandler(svcCtx))
	r.DELETE("/:id", admhandler.CityDeleteHandler(svcCtx))
	r.POST("status", admhandler.CityUpdateStatusHandler(svcCtx))
	r.POST("default", admhandler.CitySetDefaultHandler(svcCtx))
}
