package featurehandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/logic/featurelogic/sitetemplate"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/featurereq"
)

func templateLogic(c *gin.Context, svcCtx *svc.ServiceContext, admin bool) (*sitetemplate.TemplateLogic, bool) {
	userID, err := reqheader.ExtractUserId(c)
	if err != nil || userID == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户身份缺失"})
		return nil, false
	}
	tenantID := reqheader.ExtractTenantIdAllowEmpty(c)
	if !admin && tenantID == "" {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "租户身份缺失"})
		return nil, false
	}
	return &sitetemplate.TemplateLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx, TenantId: tenantID, UserId: userID, Admin: admin}, true
}

func templateID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "模板ID无效"})
		return 0, false
	}
	return uint(id), true
}

func SiteTemplateListHandler(svcCtx *svc.ServiceContext, admin bool, scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, admin)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.QuerySiteTemplateRequest](c)
		if !ok {
			return
		}
		resp, err := logic.List(*req, scope)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteTemplateDetailHandler(svcCtx *svc.ServiceContext, admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, admin)
		if !ok {
			return
		}
		id, ok := templateID(c)
		if !ok {
			return
		}
		resp, err := logic.Detail(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func ShareSiteTemplateHandler(svcCtx *svc.ServiceContext, admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, admin)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.SaveSiteTemplateRequest](c)
		if !ok {
			return
		}
		resp, err := logic.Share(*req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditSiteTemplateHandler(svcCtx *svc.ServiceContext, admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, admin)
		if !ok {
			return
		}
		id, ok := templateID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.SaveSiteTemplateRequest](c)
		if !ok {
			return
		}
		resp, err := logic.Edit(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteTemplateStatusHandler(svcCtx *svc.ServiceContext, admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, admin)
		if !ok {
			return
		}
		id, ok := templateID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.SiteTemplateStatusRequest](c)
		if !ok {
			return
		}
		resp, err := logic.Status(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSiteTemplateHandler(svcCtx *svc.ServiceContext, admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, admin)
		if !ok {
			return
		}
		id, ok := templateID(c)
		if !ok {
			return
		}
		resp, err := logic.Delete(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func ReactSiteTemplateHandler(svcCtx *svc.ServiceContext, kind string, enabled bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, false)
		if !ok {
			return
		}
		id, ok := templateID(c)
		if !ok {
			return
		}
		resp, err := logic.React(id, kind, enabled)
		fres.ResponseOtel(c, resp, err)
	}
}

func UseSiteTemplateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, false)
		if !ok {
			return
		}
		id, ok := templateID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[featurereq.UseSiteTemplateRequest](c)
		if !ok {
			return
		}
		resp, err := logic.Use(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ImportDefaultSiteTemplatesHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := templateLogic(c, svcCtx, true)
		if !ok {
			return
		}
		resp, err := logic.ImportDefaults()
		fres.ResponseOtel(c, resp, err)
	}
}
