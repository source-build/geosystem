package admhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/admlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func CreateRootAdminWxAuthQrcodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).CreateRootAdminWxAuthQrcode(c, userId)
		fres.ResponseOtel(c, resp, err)
	}
}

func CheckRootAdminWxAuthBindHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&admlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).CheckRootAdminWxAuthBind()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateAdminWxAuthQrcodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).CreateAdminWxAuthQrcode(c, userId)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryAdminWxAuthListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&admlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).QueryAdminWxAuthList()
		fres.ResponseOtel(c, resp, err)
	}
}

func ConfirmAdminWxAuthHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&admlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).ConfirmAdminWxAuth(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteAdminWxAuthHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&admlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).DeleteAdminWxAuth(id)
		fres.ResponseOtel(c, resp, err)
	}
}
