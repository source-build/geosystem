package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/authentication/api/internal/logic"
	"sourcebuild.cn/code/microservices/authentication/api/internal/svc"
	"sourcebuild.cn/code/microservices/authentication/api/internal/types"
)

func GetRoleForUserHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.PolicyAuthLogic{}).GetRoleForUser(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func AddUserGroupingPolicyHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CommonUserGroupingPolicyRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.PolicyAuthLogic{}).AddUserGroupingPolicy(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RemoveUserGroupingPolicyHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.RemoveUserGroupingPolicyRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		if req.Id == 1 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的ID"})
			return
		}

		resp, err := (&logic.PolicyAuthLogic{}).RemoveUserGroupingPolicy(req)
		fres.ResponseOtel(c, resp, err)
	}
}
