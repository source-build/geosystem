package userhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/userlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/userreq"
)

func UpdateUserInfoHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req userreq.UpdateUserInfoRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&userlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).UpdateUserInfo(req, userId)
		fres.ResponseOtel(c, resp, err)
	}
}

func UploadUserAvatarHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&userlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).UploadUserAvatar(c, userId)
		fres.ResponseOtel(c, resp, err)
	}
}

func UploadUserAvatarByUrlHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req userreq.UploadUserAvatarByUrlRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&userlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).UploadUserAvatarByUrl(req, userId)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteUserJwtHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req userreq.DeleteUserJwtRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		platformId, err := reqheader.ExtractPlatformId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&userlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).DeleteUserJwt(platformId, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetUserAllAuthHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&userlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx}).GetUserAllAuth(userId)
		fres.ResponseOtel(c, resp, err)
	}
}
