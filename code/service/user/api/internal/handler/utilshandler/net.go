package utilshandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/user/api/internal/logic/utilslogic"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
)

func QueryIpLocationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&utilslogic.UtilsLogic{}).QueryIpLocation(c)
		fres.ResponseOtel(c, resp, err)
	}
}
