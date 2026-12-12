package wshandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/online/internal/conn/device"
	"sourcebuild.cn/code/microservices/online/internal/svc"
	"sourcebuild.cn/code/microservices/online/internal/types/devicereq"
)

func WSDeviceConnectHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req devicereq.WSDeviceConnectRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		device.HandleConnection(device.ConnectParams{DeviceCode: req.DeviceCode, MachineCode: req.MachineCode}, c)
	}
}
