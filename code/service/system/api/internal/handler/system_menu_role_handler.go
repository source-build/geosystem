package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func QueryRoleMenuLogic(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.SystemMenuRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).QueryRoleMenu(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func AddMenuRoleAuthHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonMenuRoleAuthRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).AddMenuRoleAuth(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DelMenuRoleAuthHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonMenuRoleAuthRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.SystemMenuRoleLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context()}).DelMenuRoleAuth(req)
		fres.ResponseOtel(c, resp, err)
	}
}
