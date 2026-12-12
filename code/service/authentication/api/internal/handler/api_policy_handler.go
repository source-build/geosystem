package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/authentication/api/internal/logic"
	"sourcebuild.cn/code/microservices/authentication/api/internal/svc"
	"sourcebuild.cn/code/microservices/authentication/api/internal/types"
)

func PolicyListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.ApiPolicyLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).PolicyList()
		fres.ResponseOtel(c, resp, err)
	}
}

func AddPolicyHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.AddPolicyRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.ApiPolicyLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).AddPolicy(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeletePolicyHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.DeletePolicyRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.ApiPolicyLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).DeletePolicy(req)
		fres.ResponseOtel(c, resp, err)
	}
}
