package tenantuserhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/tenantuserlogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func UserDeptInfoHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantId, _ := reqheader.ExtractTenantId(c)
		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&tenantuserlogic.UserDeptLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), TenantId: tenantId, UserId: userId}).UserDeptInfo()
		fres.ResponseOtel(c, resp, err)
	}
}
