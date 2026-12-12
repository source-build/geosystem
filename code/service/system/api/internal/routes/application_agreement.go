package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// ApplicationAgreementGroup 应用协议
func ApplicationAgreementGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("application-agreement")

	r.POST("", handler.CreateApplicationAgreementHandler(svcCtx))
	r.PUT("", handler.UpdateApplicationAgreementHandler(svcCtx))
}

// CommonApplicationAgreementGroup 应用协议(公共接口)
func CommonApplicationAgreementGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("application-agreement")

	r.GET("", handler.GetApplicationAgreementHandler(svcCtx))
}
