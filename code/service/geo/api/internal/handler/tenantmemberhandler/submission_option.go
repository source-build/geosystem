package tenantmemberhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/tenantmemberlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/tenantmemberreq"
)

func SubmissionOptionOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req tenantmemberreq.QuerySubmissionOptionOptionsRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if _, _, ok := extractTenantMember(c); !ok {
			return
		}

		resp, err := (&tenantmemberlogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).SubmissionOptionOptions(req)
		fres.ResponseOtel(c, resp, err)
	}
}
