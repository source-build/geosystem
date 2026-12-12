package tenantmemberhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/tenantmemberlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantmemberreq"
)

func ActiveSmartPublishTaskListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).ActiveSmartPublishTaskList()
		fres.ResponseOtel(c, resp, err)
	}
}

func MineSmartPublishTaskListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).MineSmartPublishTaskList()
		fres.ResponseOtel(c, resp, err)
	}
}

func ClaimSmartPublishTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).ClaimSmartPublishTask(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func ReleaseSmartPublishTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).ReleaseSmartPublishTask(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func SmartPublishTaskPoolHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).SmartPublishTaskPool(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func PublishSmartPublishTaskItemHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req tenantmemberreq.PublishSmartPublishTaskItemRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).PublishSmartPublishTaskItem(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SmartPublishTaskItemListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req tenantmemberreq.QuerySmartPublishTaskItemListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SmartPublishTaskLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).SmartPublishTaskItemList(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}
