package commonhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/commonlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/commonreq"
)

func OpenCityListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req commonreq.OpenCityListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&commonlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).OpenCityList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DefaultCityHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&commonlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).DefaultCity()
		fres.ResponseOtel(c, resp, err)
	}
}
