package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/online/internal/handler/remotehandler"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
)

func RemoteGroup(g *gin.RouterGroup, manager *remotecontrol.Manager) {
	r := g.Group("remote")
	r.POST("session", remotehandler.CreateHandler(manager))
	r.DELETE("session/:id", remotehandler.RevokeHandler(manager))
}

func RemoteWSGroup(g *gin.RouterGroup, manager *remotecontrol.Manager) {
	r := g.Group("ws/remote")
	r.GET("connect", manager.Connect)
}
