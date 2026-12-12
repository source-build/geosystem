package handlerutil

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

// ExtractTenantUser 提取当前请求的租户和用户。
func ExtractTenantUser(c *gin.Context) (tenantId string, userId uint, ok bool) {
	tid, err := reqheader.ExtractTenantId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return "", 0, false
	}
	uid, err := reqheader.ExtractUserId(c)
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return "", 0, false
	}
	return tid, uid, true
}
