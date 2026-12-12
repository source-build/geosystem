package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func CreateSystemRoleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SystemRoleRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).CreateSystemRole(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateSystemRoleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		var req types.SystemRoleRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).UpdateSystemRole(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteSystemRoleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).DeleteSystemRole(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemRoleListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SystemRoleListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).SystemRoleList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemRoleTreeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).SystemRoleTree()
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemRoleOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).SystemRoleOptions()
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemRolePermissionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleName := c.Query("role_name")
		if roleName == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "role_name不能为空"})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).SystemRolePermissions(roleName)
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemRoleAssignPermissionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SystemRoleAssignPermissionsRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).SystemRoleAssignPermissions(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func FixedRolesHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).FixedRoles()
		fres.ResponseOtel(c, resp, err)
	}
}

func SystemRoleRemovePermissionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SystemRoleRemovePermissionsRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).SystemRoleRemovePermissions(req)
		fres.ResponseOtel(c, resp, err)
	}
}
