package creation

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/handlerutil"
	modulelogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/creation"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/creation"
)

func CreateAICreationTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.CreateAICreationTaskRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.ImageLibraryID != 0 && req.ImageCount <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "存在图库ID时，文章配图数量必填且需大于0"})
			return
		}

		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.AICreationLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CreateAICreationTask(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreationTaskListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.QueryCreationTaskListRequest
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

		resp, err := (&modulelogic.AICreationLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CreationTaskList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreationTaskOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.AICreationLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CreationTaskOptions()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreationPricingHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := handlerutil.ExtractTenantUser(c)
		if !ok {
			return
		}

		resp, err := (&modulelogic.AICreationLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId}).CreationPricing()
		fres.ResponseOtel(c, resp, err)
	}
}
