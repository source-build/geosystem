package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/online/internal/handler/ssehandler"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

func SSEGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("sse")

	r.GET("connect", ssehandler.SSEConnectionHandler(svcCtx))
}
