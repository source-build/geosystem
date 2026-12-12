package creationgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// Register 注册功能路由。
func Register(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	creationTemplateGroup(g, svcCtx)
	articleClassGroup(g, svcCtx)
	aiCreationGroup(g, svcCtx)
	articleGroup(g, svcCtx)
}
