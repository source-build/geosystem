package tenantusergroup

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/user/api/internal/handler/tenantuserhandler"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

// RedemptionCodeGroup 卡密兑换路由（普通用户）
func RedemptionCodeGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("redemption-code")

	r.POST("exchange", tenantuserhandler.ExchangeRedemptionCodeHandler(svcCtx))
}
