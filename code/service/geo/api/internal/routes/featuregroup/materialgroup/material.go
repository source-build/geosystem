package materialgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// Register 注册功能路由。
func Register(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	keywordGroup(g, svcCtx)
	aiDistillationExtensionGroup(g, svcCtx)
	topicsGroup(g, svcCtx)
	knowledgeBaseGroup(g, svcCtx)
}
