package tenantuserhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
)

func SitePublicationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).SitePublication(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func PublishSiteProjectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.PublishSiteProjectRequest](c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).PublishSiteProject(id, req.RevisionID)
		fres.ResponseOtel(c, resp, err)
	}
}

func UnpublishSiteProjectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, userId, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantId, userId).UnpublishSiteProject(id)
		fres.ResponseOtel(c, resp, err)
	}
}
