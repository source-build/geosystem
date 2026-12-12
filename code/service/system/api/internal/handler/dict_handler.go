package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func QueryDictListLogic(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.QueryDictListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.DictLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryDictList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryDictValueListLogic(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.QueryDictValueListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.ParentId < 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "ParentId 不能是负数"})
			return
		}

		resp, err := (&logic.DictLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryDictValueList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateDictHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonDictRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.ParentId < 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "ParentId 不能是负数"})
			return
		}

		resp, err := (&logic.DictLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CreateDict(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateDictLogicHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		var req types.CommonDictRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.DictLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).UpdateDict(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteDictHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.DictLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).DeleteDict(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryDictValuesLogic(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		label := c.Query("label")
		if label == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "key不能为空"})
			return
		}

		resp, err := (&logic.DictLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).QueryCommonDictValueList(label)
		fres.ResponseOtel(c, resp, err)
	}
}
