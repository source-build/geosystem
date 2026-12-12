package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"net/http"
)

func IPLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		blacklists := viper.GetStringSlice("ip-limit.blacklists")
		if len(blacklists) == 0 {
			c.Next()
			return
		}

		clientIP := c.ClientIP()
		for _, blacklist := range blacklists {
			if clientIP == blacklist {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 40333, "msg": "IP is forbidden"})
				return
			}
		}

		c.Next()
	}
}
