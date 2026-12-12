package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/online/internal/cache"
	"sourcebuild.cn/code/microservices/online/internal/conn/device"
)

func DeviceOnline() gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceCode := c.Param("device_code")
		if deviceCode == "" {
			deviceCode = c.Query("device_code")
		}
		if deviceCode == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 device_code"})
			c.Abort()
			return
		}

		exists, err := fit.RDB.HExists(context.Background(), device.DeviceOnlineKey(), deviceCode).Result()
		if err != nil || !exists {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备不在线"})
			c.Abort()
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		deviceInfo, err := cache.GetDeviceCache(ctx, deviceCode)
		if err != nil || deviceInfo == nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备不存在"})
			c.Abort()
			return
		}
		if deviceInfo.S != 1 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备未绑定或已被禁用"})
			c.Abort()
			return
		}

		c.Set("device_code", deviceCode)
		c.Next()
	}
}
