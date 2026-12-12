package tenanthandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/idcardno"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/tenantlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/tenantreq"
)

func AddDeptMemberHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.CommonDeptMemberRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.LoginPhone == "" || req.InitPassword == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户名或初始密码不能为空"})
			return
		}

		if len(req.LoginPhone) < 8 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户名长度必须大于8位"})
			return
		}

		if req.IdCard != "" {
			if !idcardno.Validate18IdCardNo(req.IdCard) {
				fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "请输入有效的身份证号"})
				return
			}
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).CreateDeptMember(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditDeptMemberHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		var req tenantreq.CommonDeptMemberRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.IdCard != "" {
			if !idcardno.Validate18IdCardNo(req.IdCard) {
				fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "请输入有效的身份证号"})
				return
			}
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).EditDeptMember(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DelDeptMemberHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		idParam := c.Param("id")
		if idParam == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).DelDeptMember(idParam)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeptMemberListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryDeptMemberListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: reqheader.ExtractTenantIdAllowEmpty(c), Svc: svcCtx}).DeptMemberList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GrantUserRoleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.GrantUserRoleRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.RoleName == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "角色名称不能为空"})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).GrantUserRole(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RevokeUserRoleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.RevokeUserRoleRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.RoleName == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "角色名称不能为空"})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).RevokeUserRole(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func BanAccountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.BanAccountRequest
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

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).BanAccount(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UnbanAccountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.UnbanAccountRequest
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

		resp, err := (&tenantlogic.DeptMemberLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, Svc: svcCtx}).UnbanAccount(req)
		fres.ResponseOtel(c, resp, err)
	}
}
