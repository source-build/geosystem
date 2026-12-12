package tenanthandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/tenantlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantreq"
)

func SubmissionOptionOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantreq.QuerySubmissionOptionOptionsRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if _, ok := extractTenant(c); !ok {
			return
		}

		resp, err := (&tenantlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).SubmissionOptionOptions(req)
		fres.ResponseOtel(c, resp, err)
	}
}
