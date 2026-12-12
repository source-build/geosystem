package admhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/admlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func QueryCityListByNameHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Param("name")
		if name == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：name不能为空"})
			return
		}

		resp, err := (&admlogic.CityDataSourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryCityListByName(name)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryCityChildByCodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Param("code")
		if name == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：name不能为空"})
			return
		}

		resp, err := (&admlogic.CityDataSourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryCityChildByCode(name)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryCityChildrenHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		codeParam := c.Param("code")
		if codeParam == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：parentId不能为空"})
			return
		}

		code, err := strconv.Atoi(codeParam)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：parentId必须是整数"})
			return
		}

		resp, err := (&admlogic.CityDataSourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryCityChildren(code)
		fres.ResponseOtel(c, resp, err)
	}
}
