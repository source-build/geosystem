package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func refinementGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("refinement")
	r.POST("session", tenantuserhandler.CreateRefinementSessionHandler(svcCtx))
	r.GET("history/:projectID", tenantuserhandler.ListRefinementSessionsHandler(svcCtx))
	r.GET("session/:id", tenantuserhandler.GetRefinementSessionHandler(svcCtx))
	r.POST("session/:id/turn", tenantuserhandler.CreateRefinementTurnHandler(svcCtx))
	r.GET("session/:id/page/:pageID", tenantuserhandler.PreviewRefinementPageHandler(svcCtx))
	r.POST("session/:id/confirm", tenantuserhandler.ConfirmRefinementSessionHandler(svcCtx))
	r.POST("session/:id/settle", tenantuserhandler.SettleRefinementSessionHandler(svcCtx))
	r.POST("session/:id/discard", tenantuserhandler.DiscardRefinementSessionHandler(svcCtx))
	r.GET("preview-module/:id", tenantuserhandler.PreviewRefinementModuleHandler(svcCtx))
}
