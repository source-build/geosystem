package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func RouterRule() gin.HandlerFunc {
	return func(c *gin.Context) {
		paths := strings.Split(c.Request.URL.Path, "/")
		if len(paths) > 2 {
			if paths[2] != viper.GetString("openapi.name") {
				c.Next()
				return
			}

			c.Set("openapiVerify", "OK")

			c.Next()
			return
		}

		c.Next()
	}
}
