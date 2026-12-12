package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/mediaresources"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func GetSettingConfigHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.Query("key")
		if key == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "key不能为空"})
			return
		}

		if key == mediaresources.ConfigKey {
			c.Header("Cache-Control", "no-store")
		}
		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).GetSettingConfig(key, c)
		fres.ResponseOtel(c, resp, err)
	}
}

func SaveSettingConfigHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SaveConfigRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).SaveSettingConfig(req, c.GetHeader("USER_ID"))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSmsBalanceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).GetSmsBalance(c)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetObjectStorageDomainHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).GetObjectStorageDomain()
		fres.ResponseOtel(c, resp, err)
	}
}

func IsExamineModeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		t := c.Query("type")
		if t == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "type不能为空"})
			return
		}

		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).IsExamineMode(t)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetRemoteConfigHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.GetRemoteConfigRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).GetRemoteConfig(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SaveRemoteConfigHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SaveRemoteConfigRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SettingConfigLogic{Ctx: c.Request.Context(), Svc: svcCtx}).SaveRemoteConfig(req)
		fres.ResponseOtel(c, resp, err)
	}
}
