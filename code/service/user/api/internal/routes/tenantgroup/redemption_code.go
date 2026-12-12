package tenantgroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenanthandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// RedemptionCodeGroup 卡密相关路由
func RedemptionCodeGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("redemption-code")

	r.POST("", tenanthandler.CreateRedemptionCodeHandler(svcCtx))
	r.GET("list", tenanthandler.RedemptionCodeListHandler(svcCtx))
	r.DELETE("/:id", tenanthandler.CancelRedemptionCodeHandler(svcCtx))
}
