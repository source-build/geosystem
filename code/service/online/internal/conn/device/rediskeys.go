package device

import (
	"strings"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

func DeviceOnlineKey() string {
	return rediskeys.DeviceOnlineKey(viper.GetString("service.name"))
}

func DeviceOnlineListKey() string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "DEVICE", "LIST")
}

func DeviceRoundRobinKey() string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "DEVICE", "RR_INDEX")
}

func RateLimitKey(ip string) string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "RATE", "WS", "DEVICE", ip)
}
