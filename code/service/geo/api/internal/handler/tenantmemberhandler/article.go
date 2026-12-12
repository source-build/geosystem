package tenantmemberhandler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/tenantmemberlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
)

func GetArticleHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		tenantId, userId, ok := extractTenantMember(c)
		if !ok {
			return
		}

		resp, err := (&tenantmemberlogic.ArticleLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Svc: svcCtx, TenantId: tenantId, UserId: userId}).GetArticle(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}
