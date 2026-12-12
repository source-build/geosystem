package creation

import (
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/handlerutil"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	modulelogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/creation"
)

func CreateCreationTemplateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.CreateCreationTemplateRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CreateCreationTemplate(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditCreationTemplateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req modulereq.EditCreationTemplateRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).EditCreationTemplate(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteCreationTemplateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).DeleteCreationTemplate(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteCreationTemplateBatchHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.DeleteCreationTemplateBatchRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).DeleteCreationTemplateBatch(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetCreationTemplateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).GetCreationTemplate(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func CreationTemplateOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CreationTemplateOptions()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreationTemplateListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.QueryCreationTemplateListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.CreationTemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CreationTemplateList(req)
		fres.ResponseOtel(c, resp, err)
	}
}
