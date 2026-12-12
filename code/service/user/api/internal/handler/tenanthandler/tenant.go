package tenanthandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/tenantlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func TenantOptionsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&tenantlogic.TenantLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).TenantOptions()
		fres.ResponseOtel(c, resp, err)
	}
}
