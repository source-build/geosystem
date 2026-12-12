package dashboard

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/httputil"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	dashboardlogic "sourcebuild.cn/code/microservices/user/api/internal/logic/featurelogic/dashboard"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/featurereq"
)

func ContextHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		logic, ok := requestLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := logic.Context()
		fres.ResponseOtel(c, resp, err)
	}
}

func OverviewHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := httputil.BindAndValidate[featurereq.DashboardOverviewRequest](c)
		if !ok {
			return
		}
		logic, ok := requestLogic(c, svcCtx)
		if !ok {
			return
		}
		resp, err := logic.Overview(*req)
		fres.ResponseOtel(c, resp, err)
	}
}

func requestLogic(c *gin.Context, svcCtx *svc.ServiceContext) (*dashboardlogic.DashboardLogic, bool) {
	userId, err := reqheader.ExtractUserId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return nil, false
	}
	platformId, err := reqheader.ExtractPlatformId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return nil, false
	}
	return &dashboardlogic.DashboardLogic{
		DB:         svcCtx.DB.WithContext(c.Request.Context()),
		Ctx:        c.Request.Context(),
		TenantId:   reqheader.ExtractTenantIdAllowEmpty(c),
		UserId:     userId,
		PlatformId: platformId,
	}, true
}
