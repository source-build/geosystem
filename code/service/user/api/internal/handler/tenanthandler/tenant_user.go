package tenanthandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/tenantlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
)

func CreateTenantUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.CreateTenantUserRequest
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

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).CreateTenantUser(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditTenantUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Param("user_id")
		if userId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户ID不能为空"})
			return
		}

		var req tenantreq.EditTenantUserRequest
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

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).EditTenantUser(userId, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DelTenantUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId := c.Param("user_id")
		if userId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户ID不能为空"})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).DelTenantUser(userId)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantUserListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryTenantUserListRequest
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

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).TenantUserList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func BanTenantUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.BanTenantUserRequest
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

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).BanTenantUser(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UnbanTenantUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.UnbanTenantUserRequest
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

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).UnbanTenantUser(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ForceLogoutTenantUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.ForceLogoutTenantUserRequest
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

		resp, err := (&tenantlogic.TenantUserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).ForceLogoutTenantUser(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantUserAccountListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryTenantUserAccountListRequest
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

		resp, err := (&tenantlogic.TenantUserAccountLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), TenantId: tenantId}).TenantUserAccountList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantUserAccountRecordListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryTenantUserAccountRecordListRequest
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

		resp, err := (&tenantlogic.TenantUserAccountLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), TenantId: tenantId}).TenantUserAccountRecordList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RechargeTenantUserAccountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.RechargeTenantUserAccountRequest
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

		operatorId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.TenantUserAccountLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), TenantId: tenantId}).RechargeTenantUserAccount(operatorId, req)
		fres.ResponseOtel(c, resp, err)
	}
}
