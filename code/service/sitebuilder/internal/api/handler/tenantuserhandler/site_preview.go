package tenantuserhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func PreviewSiteBuildHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		pageID := c.Query("page_id")
		if len(pageID) > 100 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "页面标识无效"})
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).PreviewSiteBuild(id, pageID)
		fres.ResponseOtel(c, resp, err)
	}
}

func PreviewSiteBuildModuleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return previewSiteModuleHandler(svcCtx, false)
}

func PreviewRefinementModuleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return previewSiteModuleHandler(svcCtx, true)
}

func previewSiteModuleHandler(svcCtx *svc.ServiceContext, refinement bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		moduleID := c.Query("module_id")
		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if moduleID == "" || len(moduleID) > 100 || err != nil || page < 1 || page > 10000 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "模块或分页参数无效"})
			return
		}
		buildID, sessionID := id, uint(0)
		if refinement {
			buildID, sessionID = 0, id
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).PreviewSiteModule(buildID, sessionID, moduleID, page)
		fres.ResponseOtel(c, resp, err)
	}
}
