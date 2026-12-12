package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// SettingsGroup 设置
func SettingsGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("settings")

	SettingsWechatConfigGroup(r, svcCtx)
	SettingsAlipayConfigGroup(r, svcCtx)

	r.GET("sms-balance", handler.GetSmsBalanceHandler(svcCtx))
	r.GET("config", handler.GetSettingConfigHandler(svcCtx))
	r.PUT("config", handler.SaveSettingConfigHandler(svcCtx))

	r.GET("remote-config", handler.GetRemoteConfigHandler(svcCtx))
	r.PUT("remote-config", handler.SaveRemoteConfigHandler(svcCtx))
	r.POST("prompts/sync", handler.SyncMainStationPromptsHandler(svcCtx))

}

// SettingsWechatConfigGroup 微信配置
func SettingsWechatConfigGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("wechat-config")

	r.GET("", handler.GetWechatConfigHandler(svcCtx))
	r.PUT("", handler.SaveWechatConfigHandler(svcCtx))
}

// SettingsAlipayConfigGroup 支付宝配置
func SettingsAlipayConfigGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("alipay-config")

	r.GET("", handler.GetAlipayConfigHandler(svcCtx))
	r.PUT("", handler.SaveAlipayConfigHandler(svcCtx))
}
