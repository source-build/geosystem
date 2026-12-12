package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// CustomerServiceGroup 客服信息
func CustomerServiceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("customer-service")

	r.GET("info", handler.QueryCustomerServiceHandler(svcCtx))
	r.POST("save", handler.SaveCustomerServiceHandler(svcCtx))
}

// CommonCustomerServiceGroup 客服信息(公共)
func CommonCustomerServiceGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("customer-service")

	r.GET("info", handler.QueryCustomerServiceHandler(svcCtx))
}
