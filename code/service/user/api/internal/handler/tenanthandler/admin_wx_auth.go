package tenanthandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/tenantlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func CreateAdminWxAuthQrcodeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId, Svc: svcCtx}).CreateAdminWxAuthQrcode(c)
		fres.ResponseOtel(c, resp, err)
	}
}

func CheckAdminWxAuthBindHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		tenantId, err := reqheader.ExtractTenantId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantlogic.AdminWxAuthLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), Ctx: c.Request.Context(), TenantId: tenantId, UserId: userId, Svc: svcCtx}).CheckAdminWxAuthBind()
		fres.ResponseOtel(c, resp, err)
	}
}
