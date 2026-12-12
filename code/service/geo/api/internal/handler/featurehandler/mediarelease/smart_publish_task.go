package mediarelease

import (
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/handlerutil"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	modulelogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
)

func CreateSmartPublishTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.CreateSmartPublishTaskRequest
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

		resp, err := (&modulelogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CreateSmartPublishTask(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SmartPublishTaskListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.QuerySmartPublishTaskListRequest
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

		resp, err := (&modulelogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).SmartPublishTaskList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SmartPublishTaskDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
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

		resp, err := (&modulelogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).SmartPublishTaskDetail(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func CancelSmartPublishTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req modulereq.CancelSmartPublishTaskRequest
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

		resp, err := (&modulelogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CancelSmartPublishTask(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}
