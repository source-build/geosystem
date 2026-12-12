package utils

import "github.com/gin-gonic/gin"

func RemoteIp(c *gin.Context) string {
	return c.Request.Header.Get("REMOTE_IP")
}
