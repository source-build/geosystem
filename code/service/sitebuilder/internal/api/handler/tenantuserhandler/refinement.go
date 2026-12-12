package tenantuserhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
)

func CreateRefinementSessionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.CreateRefinementSessionRequest](c, httputil.SimpleBindError)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).CreateRefinementSession(req.ProjectID)
		fres.ResponseOtel(c, resp, err)
	}
}

func ListRefinementSessionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		projectID, err := strconv.ParseUint(c.Param("projectID"), 10, 64)
		if err != nil || projectID == 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "项目ID无效"})
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.ListRefinementSessionsRequest](c, httputil.SimpleBindError)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).ListRefinementSessions(uint(projectID), *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetRefinementSessionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).GetRefinementSession(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateRefinementTurnHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.CreateRefinementTurnRequest](c, httputil.SimpleBindError)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).CreateRefinementTurn(id, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func PreviewRefinementPageHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		pageID := c.Param("pageID")
		if len(pageID) == 0 || len(pageID) > 100 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "页面标识无效"})
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).PreviewRefinementPage(id, pageID)
		fres.ResponseOtel(c, resp, err)
	}
}

func ConfirmRefinementSessionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).ConfirmRefinementSession(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func SettleRefinementSessionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).SettleRefinementSession(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func DiscardRefinementSessionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		id, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).DiscardRefinementSession(id)
		fres.ResponseOtel(c, resp, err)
	}
}
