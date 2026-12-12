package aidiagnose

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/aidiagnose"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	aidiagnosereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/aidiagnose"
)

func UnlockAIDiagnoseOptimizeReportHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req aidiagnosereq.UnlockAIDiagnoseOptimizeReportRequest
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

		resp, err := (&aidiagnose.AIDiagnoseOptimizeReportLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:      c.Request.Context(),
			TenantId: tenantId,
			UserId:   userId,
		}).Unlock(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetAIDiagnoseOptimizeReportListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req aidiagnosereq.GetAIDiagnoseOptimizeReportListRequest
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

		resp, err := (&aidiagnose.AIDiagnoseOptimizeReportLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:      c.Request.Context(),
			TenantId: tenantId,
			UserId:   userId,
		}).List(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetActiveAIDiagnoseOptimizeReportHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseOptimizeReportLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:      c.Request.Context(),
			TenantId: tenantId,
			UserId:   userId,
		}).Active()
		fres.ResponseOtel(c, resp, err)
	}
}

func GetAIDiagnoseOptimizeReportDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		reportID, err := strconv.Atoi(c.Param("id"))
		if err != nil || reportID <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&aidiagnose.AIDiagnoseOptimizeReportLogic{
			PG:       svcCtx.PG.WithContext(c.Request.Context()),
			Ctx:      c.Request.Context(),
			TenantId: tenantId,
			UserId:   userId,
		}).Detail(uint(reportID))
		fres.ResponseOtel(c, resp, err)
	}
}
