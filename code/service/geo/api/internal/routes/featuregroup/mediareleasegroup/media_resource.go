package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/mediaresourcehandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// mediaResourceGroup 注册媒体资源操作接口。
func mediaResourceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("media-resources", mediaresourcehandler.FeatureUserHandler(svcCtx))
	r.GET("balance", mediaresourcehandler.BalanceHandler(svcCtx))
	r.GET("media", mediaresourcehandler.MediaListHandler(svcCtx))
	r.POST("quotes", mediaresourcehandler.QuoteHandler(svcCtx))
	r.POST("orders", mediaresourcehandler.SubmitHandler(svcCtx))
	r.GET("orders", mediaresourcehandler.OrderListHandler(svcCtx))
	r.GET("orders/:id/detail", mediaresourcehandler.OrderDetailHandler(svcCtx))
	r.GET("orders/:id", mediaresourcehandler.OrderHandler(svcCtx))
	r.POST("orders/:id/withdraw", mediaresourcehandler.OrderActionHandler(svcCtx, "withdraw"))
	r.POST("orders/:id/urge", mediaresourcehandler.OrderActionHandler(svcCtx, "urge"))
	r.POST("orders/:id/refund", mediaresourcehandler.OrderActionHandler(svcCtx, "refund"))

	catalog := r.Group("catalog")
	catalog.GET("facets", mediaresourcehandler.CatalogHandler(svcCtx, "facets"))
	catalog.GET("media", mediaresourcehandler.CatalogHandler(svcCtx, "media"))
	catalog.GET("xhs", mediaresourcehandler.CatalogHandler(svcCtx, "xhs"))
	catalog.GET("short-video", mediaresourcehandler.CatalogHandler(svcCtx, "short-video"))
	catalog.GET("categories", mediaresourcehandler.CatalogHandler(svcCtx, "categories"))
	catalog.GET("properties", mediaresourcehandler.CatalogHandler(svcCtx, "properties"))
	catalog.GET("xhs/categories", mediaresourcehandler.CatalogHandler(svcCtx, "xhs/categories"))
	catalog.GET("favorite/group/list", mediaresourcehandler.CatalogHandler(svcCtx, "favorite/group/list"))
	catalog.POST("favorite/group", mediaresourcehandler.CatalogHandler(svcCtx, "favorite/group"))
	catalog.GET("favorite/ids", mediaresourcehandler.CatalogHandler(svcCtx, "favorite/ids"))
	catalog.POST("favorite", mediaresourcehandler.CatalogHandler(svcCtx, "favorite"))
	catalog.DELETE("favorite/media/:kind/:id", mediaresourcehandler.CatalogDeleteFavoriteHandler(svcCtx))
}
