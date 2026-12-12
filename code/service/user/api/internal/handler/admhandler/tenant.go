package admhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/admlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
)

func AddTenantHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.CommonTenantRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.AdminUserName == "" || req.AdminPassword == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "管理员账户和密码不能为空"})
			return
		}

		if len(req.AdminUserName) < 6 || len(req.AdminUserName) > 16 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "管理员账户长度必须在6-16位之间"})
			return
		}

		if len(req.AdminPassword) < 6 || len(req.AdminPassword) > 16 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "管理员密码长度必须在6-16位之间"})
			return
		}

		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).AddTenant(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditTenantHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId := c.Param("tenant_id")
		if tenantId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "租户ID不能为空"})
			return
		}

		var req admreq.CommonTenantRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).EditTenant(tenantId, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DelTenantHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId := c.Param("tenant_id")
		if tenantId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "租户ID不能为空"})
			return
		}

		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).DelTenant(tenantId)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId := c.Param("tenant_id")
		if tenantId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "租户ID不能为空"})
			return
		}
		statusStr := c.Query("status")
		if statusStr == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "状态不能为空"})
			return
		}

		status, err := strconv.Atoi(statusStr)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "状态参数错误,错误信息：" + err.Error()})
			return
		}

		if status != 0 && status != 1 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "状态参数错误,状态值必须为0或1"})
			return
		}

		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).EditTenantStatus(tenantId, status)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.QueryTenantListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).TenantList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId := c.Param("tenant_id")
		if tenantId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "租户ID不能为空"})
			return
		}

		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).TenantDetail(tenantId)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&admlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Svc: svcCtx}).TenantOptions()
		fres.ResponseOtel(c, resp, err)
	}
}
