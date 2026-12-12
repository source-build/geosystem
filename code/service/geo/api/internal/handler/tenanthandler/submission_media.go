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

func extractTenant(c *gin.Context) (tenantId string, ok bool) {
	tid, err := reqheader.ExtractTenantId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return "", false
	}
	return tid, true
}

func CreateSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.CreateSubmissionMediaRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).CreateSubmissionMedia(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SyncSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).SyncSubmissionMedia()
		fres.ResponseOtel(c, resp, err)
	}
}

func EditSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req tenantreq.EditSubmissionMediaRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).EditSubmissionMedia(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ToggleSubmissionMediaStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).ToggleSubmissionMediaStatus(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func BatchUpdateSubmissionMediaStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.BatchUpdateSubmissionMediaStatusRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).BatchUpdateSubmissionMediaStatus(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).DeleteSubmissionMedia(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSubmissionMediaHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).GetSubmissionMedia(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func SubmissionMediaListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QuerySubmissionMediaListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).SubmissionMediaList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SubmissionMediaTemplateListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QuerySubmissionMediaListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, ok := extractTenant(c)
		if !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionMediaLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId}).SubmissionMediaTemplateList(req)
		fres.ResponseOtel(c, resp, err)
	}
}
