package tenantuserhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/types/tenantuserreq"
)

func CreateCityStationsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		rootID, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.CreateCityStationsRequest](c, httputil.ShortBindError)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).CreateCityStations(rootID, *req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CityStationListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		rootID, ok := parseID(c)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).CityStationList(rootID)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateCityStationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, userID, ok := extractTenantUser(c)
		if !ok {
			return
		}
		stationID, ok := parseID(c)
		if !ok {
			return
		}
		req, ok := httputil.BindAndValidate[tenantuserreq.UpdateCityStationRequest](c, httputil.ShortBindError)
		if !ok {
			return
		}
		resp, err := newSiteLogic(c, svcCtx, tenantID, userID).UpdateCityStation(stationID, *req)
		fres.ResponseOtel(c, resp, err)
	}
}
