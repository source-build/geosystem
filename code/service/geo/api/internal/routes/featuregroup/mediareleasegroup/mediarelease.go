package mediareleasegroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

// Register 注册功能路由。
func Register(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	submissionOptionGroup(g, svcCtx)
	submissionMediaGroup(g, svcCtx)
	submissionSingleMediaOrderGroup(g, svcCtx)
	smartPublishTaskGroup(g, svcCtx)
	favoriteGroup(g, svcCtx)
	mediaResourceGroup(g, svcCtx)
}
