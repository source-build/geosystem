package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/authentication/api/internal/handler"
	"sourcebuild.cn/code/microservices/authentication/api/internal/svc"
)

// ApiResourceGroup API资源
func ApiResourceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("api-resource")

	r.GET("list", handler.ApiResourceListHandler(svcCtx))
	r.POST("add", handler.AddApiResourceHandler(svcCtx))
	r.PUT("edit/:id", handler.EditApiResourceHandler(svcCtx))
	r.DELETE("del/:id", handler.DeleteApiResourceHandler(svcCtx))
	r.PATCH("update-describe/:id", handler.UpdateApiResourceDescribeHandler(svcCtx))
	r.PATCH("update-resource/:id", handler.UpdateApiResourceHandler(svcCtx))
}
