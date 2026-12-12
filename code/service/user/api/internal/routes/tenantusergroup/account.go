package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// AccountGroup 租户普通用户账户路由
func AccountGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("account")

	r.GET("info", tenantuserhandler.AccountInfoHandler(svcCtx))
	r.GET("stats", tenantuserhandler.AccountStatsHandler(svcCtx))
	r.GET("record/list", tenantuserhandler.AccountRecordListHandler(svcCtx))
	r.GET("heatmap", tenantuserhandler.AccountHeatmapHandler(svcCtx))
}
