package commonhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/commonlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func QueryCityByCityCodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		codeParam := c.Param("code")
		if codeParam == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：parentId不能为空"})
			return
		}

		resp, err := (&commonlogic.CityDataSourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryCityByCityCode(codeParam)
		fres.ResponseOtel(c, resp, err)
	}
}
