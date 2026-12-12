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

func QueryUserListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryUserListRequest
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

		resp, err := (&tenantlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId}).QueryUserList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetUserStatusCountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.GetUserStatusCountRequest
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

		resp, err := (&tenantlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId}).GetUserStatusCount(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetUserPlatformTypeCountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId}).GetUserPlatformTypeCount()
		fres.ResponseOtel(c, resp, err)
	}
}

func UnboundUserListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId}).UnboundUserList()
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryLoginRecordListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryLoginRecordListRequest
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

		resp, err := (&tenantlogic.UserLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId}).QueryLoginRecordList(req)
		fres.ResponseOtel(c, resp, err)
	}
}
