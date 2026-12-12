package tenantmemberhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/tenantmemberlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantmemberreq"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func extractTenantMember(c *gin.Context) (tenantId string, userId uint, ok bool) {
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

func SubmissionSingleMediaOrderListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantmemberreq.QuerySubmissionSingleMediaOrderListRequest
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

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).SubmissionSingleMediaOrderList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ClaimSubmissionSingleMediaOrderHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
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

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).ClaimSubmissionSingleMediaOrder(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func PublishSubmissionSingleMediaOrderItemHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantmemberreq.PublishSubmissionSingleMediaOrderItemRequest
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

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).PublishSubmissionSingleMediaOrderItem(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RefundSubmissionSingleMediaOrderHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		var req tenantmemberreq.RefundSubmissionSingleMediaOrderRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).RefundSubmissionSingleMediaOrder(uint(id), req.Remark)
		fres.ResponseOtel(c, resp, err)
	}
}

func RefundSubmissionSingleMediaOrderItemHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantmemberreq.RefundSubmissionSingleMediaOrderItemRequest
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

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).RefundSubmissionSingleMediaOrderItem(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetOrderSubmitterHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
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

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).GetOrderSubmitter(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func CountSubmissionSingleMediaOrderHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).CountSubmissionSingleMediaOrder()
		fres.ResponseOtel(c, resp, err)
	}
}

func SubmissionSingleMediaOrderPerformanceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SubmissionSingleMediaOrderLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).SubmissionSingleMediaOrderPerformance()
		fres.ResponseOtel(c, resp, err)
	}
}
