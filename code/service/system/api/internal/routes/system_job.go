package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// SystemJobGroup 系统定时任务管理
func SystemJobGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("job")

	r.GET("list", handler.QuerySystemJobListHandler(svcCtx))
	r.GET("detail/:id", handler.GetSystemJobHandler(svcCtx))
	r.POST("add", handler.CreateSystemJobHandler(svcCtx))
	r.PUT("put/:id", handler.UpdateSystemJobHandler(svcCtx))
	r.PUT("start/:id", handler.StartSystemJobHandler(svcCtx))
	r.PUT("stop/:id", handler.StopSystemJobHandler(svcCtx))
	r.POST("run/:id", handler.RunSystemJobHandler(svcCtx))
	r.DELETE("del/:id", handler.DeleteSystemJobHandler(svcCtx))
}
