package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	modulehandler "sourcebuild.cn/code/microservices/geo/api/internal/handler/featurehandler/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func favoriteGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("favorite")

	r.POST("group", modulehandler.CreateMediaFavoriteGroupHandler(svcCtx))
	r.PUT("group/:id", modulehandler.EditMediaFavoriteGroupHandler(svcCtx))
	r.DELETE("group/:id", modulehandler.DeleteMediaFavoriteGroupHandler(svcCtx))
	r.GET("group/list", modulehandler.MediaFavoriteGroupListHandler(svcCtx))
	r.POST("", modulehandler.CreateMediaFavoriteHandler(svcCtx))
	r.DELETE("item/:id", modulehandler.DeleteMediaFavoriteHandler(svcCtx))
	r.DELETE("media/:media_id", modulehandler.DeleteMediaFavoriteByMediaHandler(svcCtx))
	r.GET("list", modulehandler.MediaFavoriteListHandler(svcCtx))
	r.GET("ids", modulehandler.MediaFavoriteIdsHandler(svcCtx))
}
