package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// CommonSettingsGroup 公共设置
func CommonSettingsGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("settings")

	r.GET("osd-domain", handler.GetObjectStorageDomainHandler(svcCtx))
	r.GET("is-examine", handler.IsExamineModeHandler(svcCtx))
}
