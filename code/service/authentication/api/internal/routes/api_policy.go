package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/authentication/api/internal/handler"
	"sourcebuild.cn/code/microservices/authentication/api/internal/svc"
)

// ApiPolicyGroup API策略
func ApiPolicyGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("api-policy")

	r.GET("list", handler.PolicyListHandler(svcCtx))
	r.POST("add", handler.AddPolicyHandler(svcCtx))
	r.DELETE("del", handler.DeletePolicyHandler(svcCtx))
}
