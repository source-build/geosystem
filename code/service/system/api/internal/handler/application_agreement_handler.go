package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func CreateApplicationAgreementHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CreateApplicationAgreementRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.ApplicationAgreementLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CreateApplicationAgreement(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateApplicationAgreementHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.UpdateApplicationAgreementRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}

		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.ApplicationAgreementLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).UpdateApplicationAgreement(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetApplicationAgreementHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.Query("key")
		if key == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "key不能为空"})
			return
		}

		resp, err := (&logic.ApplicationAgreementLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetApplicationAgreement(key)
		fres.ResponseOtel(c, resp, err)
	}
}
