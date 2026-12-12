package rediskeys

import (
	"github.com/spf13/viper"
	cachekeys "sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

func DeviceRegistryKey() string {
	return cachekeys.DeviceRegistryKey(viper.GetString("service.name"))
}
