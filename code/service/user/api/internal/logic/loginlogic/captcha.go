package loginlogic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
)

const consumeCaptchaTokenScript = `
local value = redis.call('GET', KEYS[1])
if not value then
    return 0
end
if value ~= ARGV[1] then
    return 0
end
redis.call('DEL', KEYS[1])
return 1
`

// LoginCaptchaEnabled 判断是否启用账号密码登录验证码。
func LoginCaptchaEnabled() bool {
	return viper.GetBool("captcha.login.enabled")
}

// LoginCaptchaIP 获取经 gateway 覆盖后的可信客户端 IP。
func LoginCaptchaIP(c *gin.Context) string {
	ip := reqheader.RemoteIp(c)
	if ip == "" {
		ip = c.ClientIP()
	}
	return ip
}

// ConsumeLoginCaptcha 校验并原子消费登录验证码 token。
func ConsumeLoginCaptcha(ctx context.Context, rdb redis.UniversalClient, token, purpose, ip string) (bool, error) {
	if rdb == nil || token == "" || purpose == "" || ip == "" {
		return false, nil
	}

	digest := sha256.Sum256([]byte(token))
	tokenKey := rediskeys.NewUserLogin().CaptchaToken(purpose, hex.EncodeToString(digest[:]))
	result, err := rdb.Eval(ctx, consumeCaptchaTokenScript, []string{tokenKey}, ip).Int()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}
