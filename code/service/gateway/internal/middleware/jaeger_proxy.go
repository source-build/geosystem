package middleware

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/utils/cryptoutil"
)

var jaegerParsedTarget *url.URL

var jaegerCipher *cryptoutil.AESCipher

func JaegerProxy() gin.HandlerFunc {
	if c, err := cryptoutil.NewAESCipher(os.Getenv("AES_SENSITIVE_DATA")); err == nil {
		jaegerCipher = c
	}
	jaegerParsedTarget, _ = url.Parse(viper.GetString("otel.ui_url"))

	return func(c *gin.Context) {
		path := c.Request.URL.Path

		if path != "/jaeger" && !strings.HasPrefix(path, "/jaeger/") {
			c.Next()
			return
		}

		userId := extractUserIDFromToken(c)
		if userId == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "请先登录",
			})
			return
		}

		allowedIDs := viper.GetIntSlice("jaeger.allowed_user_ids")
		if userId != 1 && !isAllowed(userId, allowedIDs) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code": 403,
				"msg":  "无权访问该系统",
			})
			return
		}

		proxy := &httputil.ReverseProxy{
			Rewrite: func(preq *httputil.ProxyRequest) {
				preq.Out.URL.Scheme = jaegerParsedTarget.Scheme
				preq.Out.URL.Host = jaegerParsedTarget.Host
				preq.Out.URL.Path = strings.TrimPrefix(preq.Out.URL.Path, "/jaeger")
				if preq.Out.URL.Path == "" {
					preq.Out.URL.Path = "/"
				}
				preq.SetXForwarded()
			},
		}

		proxy.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

func extractUserIDFromToken(c *gin.Context) int {
	token, err := c.Cookie("tk")
	if err != nil || token == "" {
		return 0
	}

	jwtContent, err := jwt.ParseWithClaims(token, &JwtOptions{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(viper.GetString("jwt.signing")), nil
	})
	if err != nil || jwtContent == nil {
		return 0
	}

	claims, ok := jwtContent.Claims.(*JwtOptions)
	if !ok || claims.ID == "" {
		return 0
	}

	if jaegerCipher == nil {
		return 0
	}

	idContent, err := jaegerCipher.CBCDecryptFromBase64(claims.ID)
	if err != nil {
		return 0
	}

	parts := strings.Split(string(idContent), "-")
	if len(parts) < 3 {
		return 0
	}

	userId, _ := strconv.Atoi(parts[1])

	return userId
}

func isAllowed(userId int, allowedIDs []int) bool {
	for _, id := range allowedIDs {
		if userId == id {
			return true
		}
	}
	return false
}
