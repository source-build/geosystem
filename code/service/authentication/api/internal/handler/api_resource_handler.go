package handler

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/authentication/api/internal/logic"
	"sourcebuild.cn/code/microservices/authentication/api/internal/svc"
	"sourcebuild.cn/code/microservices/authentication/api/internal/types"
)

func ApiResourceListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.ApiResourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).ApiResourceList()
		fres.ResponseOtel(c, resp, err)
	}
}

func AddApiResourceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonResourceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.Mode == 2 {
			req.Type = 0
		}

		if req.Mode == 1 && strings.Contains(req.Resource, "supreme") {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "禁止将root接口当做资源"})
			return
		}

		if req.ParentId < 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "parent_id 不能小于0"})
			return
		}

		resp, err := (&logic.ApiResourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).AddApiResource(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditApiResourceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonResourceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.ApiResourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).EditApiResource(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteApiResourceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.ApiResourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).DeleteApiResource(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateApiResourceDescribeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.UpdateDescribeRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.ApiResourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).UpdateApiResourceDescribe(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateApiResourceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.UpdateResourceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.ApiResourceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).UpdateApiResource(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}
