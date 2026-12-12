package admhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/admlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/admreq"
)

func CityListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.CityListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CityList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CityDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id不能为空"})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CityDetail(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CityAddHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.CityAddRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CityAdd(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CityEditHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.CityEditRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CityEdit(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CityDeleteHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id不能为空"})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CityDelete(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func CityUpdateStatusHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.CityUpdateStatusRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CityUpdateStatus(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CitySetDefaultHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req admreq.CitySetDefaultRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&admlogic.CityLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CitySetDefault(req)
		fres.ResponseOtel(c, resp, err)
	}
}
