package loginhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/loginlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/loginreq"
)

func TenantLoginHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginreq.TenantLoginRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&loginlogic.TenantLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).TenantLogin(req, c)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetTenantAdminWxAuthLoginQrCodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&loginlogic.TenantLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).GetTenantAdminWxAuthLoginQrCode(c)
		fres.ResponseOtel(c, resp, err)
	}
}

func CheckTenantLoginWxQrCodeStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id不能为空"})
			return
		}

		resp, err := (&loginlogic.TenantLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).CheckTenantLoginWxQrCodeStatus(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantWxQrCodeLoginHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id不能为空"})
			return
		}

		var req loginreq.DeviceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&loginlogic.TenantLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).TenantWxQrCodeLogin(id, c, req)
		fres.ResponseOtel(c, resp, err)
	}
}
