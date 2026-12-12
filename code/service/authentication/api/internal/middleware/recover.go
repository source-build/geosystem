package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func RecoverHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func(c *gin.Context) {
			if err := recover(); err != nil {
				ip := reqheader.RemoteIp(c)
				fmt.Println("[服务崩溃警告] 已自动恢复", "ip", ip, "err", err)
			}
		}(c)

		c.Next()
	}
}
