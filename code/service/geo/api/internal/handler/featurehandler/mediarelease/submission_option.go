package mediarelease

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/handler/handlerutil"
	modulelogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/mediarelease"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/mediarelease"
)

func SubmissionOptionOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req modulereq.QuerySubmissionOptionOptionsRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if _, _, ok := handlerutil.ExtractTenantUser(c); !ok {
			return
		}

		resp, err := (&modulelogic.SubmissionOptionLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx}).SubmissionOptionOptions(req)
		fres.ResponseOtel(c, resp, err)
	}
}
