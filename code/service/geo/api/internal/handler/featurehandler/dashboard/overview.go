package dashboard

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	dashboardlogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/dashboard"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	dashboardreq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/dashboard"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func OverviewHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := httputil.BindAndValidate[dashboardreq.QueryDashboardRequest](c)
		if !ok {
			return
		}
		userId, err := reqheader.ExtractUserId(c)
		if err != nil || userId == 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户身份缺失"})
			return
		}
		platformId, err := reqheader.ExtractPlatformId(c)
		if err != nil || platformId == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "用户平台身份缺失"})
			return
		}
		resp, err := (&dashboardlogic.OverviewLogic{
			PG:  svcCtx.PG.WithContext(c.Request.Context()),
			Ctx: c.Request.Context(), TenantId: reqheader.ExtractTenantIdAllowEmpty(c), UserId: userId, PlatformId: platformId,
		}).Overview(req.Days)
		fres.ResponseOtel(c, resp, err)
	}
}
