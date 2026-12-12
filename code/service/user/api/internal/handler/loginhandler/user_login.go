package loginhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/loginlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/loginreq"
)

func QueryUserMpLoginCheckHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "code参数不能为空"})
			return
		}

		resp, err := (&loginlogic.UserLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).QueryUserMpLoginCheck(code)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryUserAlipayLoginCheckHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := c.Query("code")
		if code == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "code参数不能为空"})
			return
		}

		resp, err := (&loginlogic.UserLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).QueryUserAlipayLoginCheck(code)
		fres.ResponseOtel(c, resp, err)
	}
}

func UserWxMpLoginHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginreq.UserWxMpLoginRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&loginlogic.UserLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).UserWxMpLogin(req, c)
		fres.ResponseOtel(c, resp, err)
	}
}

func UserAlipayMpLoginHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req loginreq.UserAlipayMpLoginRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&loginlogic.UserLoginLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).UserAlipayMpLogin(req, c)
		fres.ResponseOtel(c, resp, err)
	}
}
