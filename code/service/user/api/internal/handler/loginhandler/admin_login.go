package loginhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/loginlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/loginreq"
)

func AdmLoginHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginreq.AdmLoginRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&loginlogic.AdminLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).AdmLogin(req, c)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetRootAdminWxAuthLoginQrCodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&loginlogic.AdminLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).GetRootAdminWxAuthLoginQrCode(c)
		fres.ResponseOtel(c, resp, err)
	}
}

func CheckRootLoginWxQrCodeStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id不能为空"})
			return
		}

		resp, err := (&loginlogic.AdminLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).CheckRootLoginWxQrCodeStatus(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func RootAdminWxQrCodeLoginHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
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

		resp, err := (&loginlogic.AdminLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).RootAdminWxQrCodeLogin(id, c, req)
		fres.ResponseOtel(c, resp, err)
	}
}
