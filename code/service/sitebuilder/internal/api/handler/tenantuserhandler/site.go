package tenantuserhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/logic/tenantuserlogic"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
)

func extractTenantUser(c *gin.Context) (tenantId string, userId uint, ok bool) {
	tenantId, err := reqheader.ExtractTenantId(c)
	if err != nil || tenantId == "" {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "租户身份缺失"})
		return "", 0, false
	}
	userId, err = reqheader.ExtractUserId(c)
	if err != nil || userId == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户身份缺失"})
		return "", 0, false
	}
	return tenantId, userId, true
}

func newSiteLogic(c *gin.Context, svcCtx *svc.ServiceContext, tenantId string, userId uint) *tenantuserlogic.SiteLogic {
	return &tenantuserlogic.SiteLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx, TenantId: tenantId, UserId: userId}
}

func CreateSiteProjectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.CreateSiteProjectRequest](c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).CreateSiteProject(*req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteProjectListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.QuerySiteProjectListRequest](c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SiteProjectList(*req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSiteProjectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).GetSiteProject(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateSiteProjectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.UpdateSiteProjectRequest](c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).UpdateSiteProject(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSiteProjectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).DeleteSiteProject(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteRevisionListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		projectID, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SiteRevisionList(projectID)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSiteRevisionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).GetSiteRevision(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateSiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		projectID, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.CreateSiteBuildRequest](c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).CreateSiteBuild(projectID, c.GetHeader("Idempotency-Key"), *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteBuildQuoteHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SiteBuildQuote(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CancelSiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).CancelSiteBuild(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func RetrySiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).RetrySiteBuild(id, c.GetHeader("Idempotency-Key"))
		fres.ResponseOtel(c, resp, err)
	}
}

func SettleSiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SettleSiteBuild(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetSiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).GetSiteBuild(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteArtifactListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		projectID, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SiteArtifactList(projectID)
		fres.ResponseOtel(c, resp, err)
	}
}

func SiteBuildListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		projectID, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SiteBuildList(projectID)
		fres.ResponseOtel(c, resp, err)
	}
}

func DownloadSiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		buildID, ok := parseID(c)
		if !ok {
			return
		}
		newSiteLogic(c, svcCtx, tenantId, userId).DownloadSiteBuild(c, buildID)
	}
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的id"})
		return 0, false
	}
	return uint(id), true
}
