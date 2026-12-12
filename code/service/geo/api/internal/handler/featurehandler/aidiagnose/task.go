package aidiagnose

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/access"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/aidiagnose"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	aidiagnosereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/aidiagnose"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func CreateAIDiagnoseTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req aidiagnosereq.CreateAIDiagnoseTaskRequest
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

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		platformId, err := reqheader.ExtractPlatformId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseTaskLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:      c.Request.Context(),
			Svc:      svcCtx,
			TenantId: tenantId,
			UserId:   userId,
		}).CreateAIDiagnoseTask(platformId, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func LatestTaskListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseTaskLogic{
			PG:     svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:    c.Request.Context(),
			Svc:    svcCtx,
			UserId: userId,
		}).LatestTaskList()
		fres.ResponseOtel(c, resp, err)
	}
}

func CancelAIDiagnoseTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req aidiagnosereq.CancelAIDiagnoseTaskRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseTaskLogic{
			PG:     svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:    c.Request.Context(),
			Svc:    svcCtx,
			UserId: userId,
		}).CancelAIDiagnoseTask(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func AdminCancelAIDiagnoseTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req aidiagnosereq.AdminCancelAIDiagnoseTaskRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseTaskLogic{
			PG:  svcCtx.PG.WithContext(c.Request.Context()),
			Ctx: c.Request.Context(),
			Svc: svcCtx,
		}).AdminCancelAIDiagnoseTask(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetDiagnosisReportListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req aidiagnosereq.GetDiagnosisReportListRequest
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

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantScope, err := access.CanManageTenant(c, userId)
		if err != nil {
			resp, queryErr := fres.InternalErrResp(fres.StatusInternalErr, "查询权限失败")
			fres.ResponseOtel(c, resp, queryErr)
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseTaskLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:      c.Request.Context(),
			TenantId: tenantId,
			UserId:   userId,
		}).GetDiagnosisReportList(req, tenantScope)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetDiagnosisReportDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskId, err := strconv.Atoi(c.Param("id"))
		if err != nil || taskId <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantScope, err := access.CanManageTenant(c, userId)
		if err != nil {
			resp, queryErr := fres.InternalErrResp(fres.StatusInternalErr, "查询权限失败")
			fres.ResponseOtel(c, resp, queryErr)
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseTaskLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			TenantId: tenantId,
			UserId:   userId,
		}).GetDiagnosisReportDetail(uint(taskId), tenantScope)
		fres.ResponseOtel(c, resp, err)
	}
}
