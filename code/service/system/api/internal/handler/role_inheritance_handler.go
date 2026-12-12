package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func RoleInheritanceListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.RoleInheritanceLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).RoleInheritanceList()
		fres.ResponseOtel(c, resp, err)
	}
}

func AddRoleInheritanceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.RoleInheritanceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.RoleInheritanceLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).AddRoleInheritance(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RemoveRoleInheritanceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.RoleInheritanceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.RoleInheritanceLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).RemoveRoleInheritance(req)
		fres.ResponseOtel(c, resp, err)
	}
}
