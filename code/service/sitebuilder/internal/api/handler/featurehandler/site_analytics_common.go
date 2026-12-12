package featurehandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/logic/featurelogic/siteanalytics"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func analyticsLogic(c *gin.Context, svcCtx *svc.ServiceContext) (*siteanalytics.AnalyticsLogic, bool) {
	userID, err := reqheader.ExtractUserId(c)
	if err != nil || userID == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户身份缺失"})
		return nil, false
	}
	platformID, err := reqheader.ExtractPlatformId(c)
	if err != nil || (platformID[0] != '1' && platformID[0] != '2' && platformID[0] != '3') {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户平台身份无效"})
		return nil, false
	}
	return &siteanalytics.AnalyticsLogic{
		PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context(), Svc: svcCtx,
		TenantId: reqheader.ExtractTenantIdAllowEmpty(c), UserId: userID, PlatformId: platformID,
	}, true
}

func analyticsID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "项目ID无效"})
		return 0, false
	}
	return uint(id), true
}
