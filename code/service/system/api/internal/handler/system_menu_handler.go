package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func AddMenuHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonMenuRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).AddMenu(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditMenuHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}
		var req types.CommonMenuRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).EditMenu(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DelMenuHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).DelMenu(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func AllMenuListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).AllMenuList()
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryUserMenuListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: err.Error()})
			return
		}

		platformId, err := reqheader.ExtractPlatformId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).QueryUserMenuList(platformId, uid)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateMenuNumberHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		var req types.MenuNumberRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).UpdateMenuNumber(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func QueryUserButtonPermissionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusInternalErr, ErrMsg: err.Error()})
			return
		}

		platformId, err := reqheader.ExtractPlatformId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).QueryUserButtonPermissions(platformId, uid)
		fres.ResponseOtel(c, resp, err)
	}
}
