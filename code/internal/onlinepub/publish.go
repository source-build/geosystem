package onlinepub

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

type pubsubMessage struct {
	OwnerID string      `json:"ownerId"`
	Data    interface{} `json:"data"`
}

func DeviceChannel() string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "CHANNEL", "DEVICE")
}

func UserChannel() string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "CHANNEL", "USER")
}

func DeviceRequestChannel() string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "CHANNEL", "DEVICE", "REQ")
}

func DeviceResponseChannel() string {
	return fit.StringSpliceTag(":", rediskeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "CHANNEL", "DEVICE", "RESP")
}

func mustRedis() {
	if fit.RDB == nil {
		panic("onlinepub: Redis 实例未初始化，请先初始化 Redis 连接（fit.NewRedis / fit.NewRedisDefaultClient）")
	}
}

func PublishToDevice(ctx context.Context, deviceCode string, data interface{}) error {
	mustRedis()
	return publish(ctx, DeviceChannel(), deviceCode, data)
}

func PublishToUser(ctx context.Context, userID string, data interface{}) error {
	mustRedis()
	return publish(ctx, UserChannel(), userID, data)
}

func publish(ctx context.Context, channel string, ownerID string, data interface{}) error {
	msg := pubsubMessage{
		OwnerID: ownerID,
		Data:    data,
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("onlinepub: 消息序列化失败: %w", err)
	}

	return fit.RDB.Publish(ctx, channel, string(jsonData)).Err()
}
