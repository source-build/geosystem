package admingroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/adminhandler"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// AdminGroup 管理员路由
func AdminGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("admin")
	r.POST("ai-config/test", adminhandler.TestAIConfigHandler(svcCtx))

	submissionOptionGroup(r, svcCtx)
	submissionMediaGroup(r, svcCtx)
}
