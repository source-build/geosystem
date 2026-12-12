package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// UserDeptGroup 用户所属租户与部门相关路由
func UserDeptGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("user")

	r.GET("dept", tenantuserhandler.UserDeptInfoHandler(svcCtx))
}
