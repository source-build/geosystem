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

func UpdateTenantPricingHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.UpdateTenantPricingRequest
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

		resp, err := (&tenantlogic.PricingLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), TenantId: tenantId}).UpdateTenantPricing(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func TenantPricingInfoHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.PricingLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), TenantId: tenantId}).TenantPricingInfo()
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemPricingInfoHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&tenantlogic.PricingLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).SystemPricingInfo()
		fres.ResponseOtel(c, resp, err)
	}
}
