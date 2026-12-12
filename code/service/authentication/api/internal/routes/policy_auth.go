package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/authentication/api/internal/handler"
	"sourcebuild.cn/code/microservices/authentication/api/internal/svc"
)

// PolicyAuthGroup 策略授权
func PolicyAuthGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("policy-auth")

	r.GET("role-for-user/:id", handler.GetRoleForUserHandler(svcCtx))
	r.POST("user-policy", handler.AddUserGroupingPolicyHandler(svcCtx))
	r.PUT("remove-user-policy", handler.RemoveUserGroupingPolicyHandler(svcCtx))
}
