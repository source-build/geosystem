package ssehandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/online/internal/sse"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

func SSEConnectionHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		platformId, err := reqheader.ExtractPlatformId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		sse.GetServer().HandleConnection(sse.NewConnectOptions{UserID: platformId, IP: reqheader.RemoteIp(c)}, c)
	}
}
