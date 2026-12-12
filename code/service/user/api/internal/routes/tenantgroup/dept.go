package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// DeptGroup 部门
func DeptGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("dept")

	r.GET("list", tenanthandler.DeptListHandler(svcCtx))
	r.GET("options", tenanthandler.DeptOptionsHandler(svcCtx))
	r.POST("", tenanthandler.AddDeptHandler(svcCtx))
	r.PUT("/:id", tenanthandler.EditDeptHandler(svcCtx))
	r.DELETE("/:id", tenanthandler.DelDeptHandler(svcCtx))
}
