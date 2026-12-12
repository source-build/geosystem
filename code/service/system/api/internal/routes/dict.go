package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// DictGroup 字典管理
func DictGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("dict")

	r.GET("list", handler.QueryDictListLogic(svcCtx))
	r.GET("value-list", handler.QueryDictValueListLogic(svcCtx))
	r.POST("add", handler.CreateDictHandler(svcCtx))
	r.PUT("put/:id", handler.UpdateDictLogicHandler(svcCtx))
	r.DELETE("del/:id", handler.DeleteDictHandler(svcCtx))
}

// CommonDictGroup 公开字典
func CommonDictGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("dict")

	r.GET("values", handler.QueryDictValuesLogic(svcCtx))
}
