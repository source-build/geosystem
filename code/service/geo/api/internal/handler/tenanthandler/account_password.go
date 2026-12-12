package tenanthandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/tenantlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantreq"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func extractTenantUser(c *gin.Context) (tenantId string, userId uint, ok bool) {
	tid, err := reqheader.ExtractTenantId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return "", 0, false
	}
	uid, err := reqheader.ExtractUserId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return "", 0, false
	}
	return tid, uid, true
}

func CreateAccountPasswordHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.CreateAccountPasswordRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.AccountPasswordLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CreateAccountPassword(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditAccountPasswordHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req tenantreq.EditAccountPasswordRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.AccountPasswordLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).EditAccountPassword(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteAccountPasswordHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.AccountPasswordLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).DeleteAccountPassword(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetAccountPasswordHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.AccountPasswordLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).GetAccountPassword(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func AccountPasswordListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QueryAccountPasswordListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.AccountPasswordLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).AccountPasswordList(req)
		fres.ResponseOtel(c, resp, err)
	}
}
