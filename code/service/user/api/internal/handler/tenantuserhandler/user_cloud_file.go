package tenantuserhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/tenantuserlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantuserreq"
)

func GetUserCloudUploadCredentialHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantuserreq.GetUserCloudUploadCredentialRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantuserlogic.UserCloudFileLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), PG: svcCtx.PG.WithContext(c.Request.Context()), TenantId: tenantId, UserId: userId}).GetUserCloudUploadCredential(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SaveUserCloudFileHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantuserreq.SaveUserCloudFileRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantuserlogic.UserCloudFileLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), PG: svcCtx.PG.WithContext(c.Request.Context()), TenantId: tenantId, UserId: userId}).SaveUserCloudFile(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UserCloudFileListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantuserreq.QueryUserCloudFileListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantuserlogic.UserCloudFileLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), PG: svcCtx.PG.WithContext(c.Request.Context()), TenantId: tenantId, UserId: userId}).UserCloudFileList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteUserCloudFileHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantuserlogic.UserCloudFileLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), PG: svcCtx.PG.WithContext(c.Request.Context()), TenantId: tenantId, UserId: userId}).DeleteUserCloudFile(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func UserCloudSpaceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantuserlogic.UserCloudFileLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), PG: svcCtx.PG.WithContext(c.Request.Context()), TenantId: tenantId, UserId: userId}).UserCloudSpace()
		fres.ResponseOtel(c, resp, err)
	}
}
