package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// CustomerGroup 客户管理路由
func CustomerGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("customer")
	r.POST("create", handler.CreateCustomerHandler(svcCtx))
	r.GET("list", handler.CustomerListHandler(svcCtx))
	r.GET("detail/:customer_id", handler.GetCustomerHandler(svcCtx))
	r.PUT("edit/:customer_id", handler.EditCustomerHandler(svcCtx))
	r.POST("rotate-key/:customer_id", handler.RotateCustomerKeyHandler(svcCtx))
}
