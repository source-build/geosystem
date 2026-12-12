package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func VerifyUpdateNotificationConfigHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 12<<10)
		var req types.VerifyUpdateNotificationConfigRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误：" + err.Error()})
			return
		}
		resp, err := (&logic.UpdateNotificationConfigLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).Verify(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func ReportUpdateNotificationReadHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.ReportUpdateNotificationReadRequest](c)
		if !ok {
			return
		}
		resp, err := (&logic.UpdateNotificationReadLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).ReportUpdateNotificationRead(req)
		fres.ResponseOtel(c, resp, err)
	}
}
