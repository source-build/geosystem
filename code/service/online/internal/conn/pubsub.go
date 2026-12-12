package conn

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/onlinepub"
)

func StartPubSubscriber(ctx context.Context) {
	if fit.RDB == nil {
		panic("conn: Redis 实例未初始化，请先初始化 Redis 连接")
	}

	rawClient := fit.RDB.GetRawClient()

	subscribe(ctx, rawClient, onlinepub.DeviceChannel(), handleDeviceMessage)
	subscribe(ctx, rawClient, onlinepub.UserChannel(), handleUserMessage)
	subscribe(ctx, rawClient, onlinepub.DeviceRequestChannel(), handleDeviceRequestMessage)
	subscribe(ctx, rawClient, onlinepub.DeviceResponseChannel(), handleDeviceResponseMessage)
}

func subscribe(ctx context.Context, rawClient interface{}, channel string, handler func(*redis.Message)) {
	var sub *redis.PubSub

	switch c := rawClient.(type) {
	case *redis.Client:
		sub = c.Subscribe(ctx, channel)
	case *redis.ClusterClient:
		sub = c.Subscribe(ctx, channel)
	default:
		flog.Error("不支持的 Redis 客户端类型", zap.String("channel", channel))
		return
	}

	flog.Info("Redis Pub/Sub 订阅已启动", zap.String("channel", channel))

	go func() {
		defer sub.Close()
		ch := sub.Channel()
		for {
			select {
			case <-ctx.Done():
				flog.Info("Redis Pub/Sub 订阅已停止", zap.String("channel", channel))
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				handler(msg)
			}
		}
	}()
}

func handleDeviceMessage(msg *redis.Message) {
	var psMsg struct {
		OwnerID string      `json:"ownerId"`
		Action  string      `json:"action"`
		Data    interface{} `json:"data"`
	}
	if err := json.Unmarshal([]byte(msg.Payload), &psMsg); err != nil {
		flog.Error("设备消息解析失败", zap.Error(err))
		return
	}
	if psMsg.OwnerID == "" {
		return
	}

	_ = GetServer().SendToDevice(psMsg.OwnerID, MessageAction(psMsg.Action), psMsg.Data)
}

func handleUserMessage(msg *redis.Message) {
	var psMsg struct {
		OwnerID string      `json:"ownerId"`
		Data    interface{} `json:"data"`
	}
	if err := json.Unmarshal([]byte(msg.Payload), &psMsg); err != nil {
		flog.Error("用户消息解析失败", zap.Error(err))
		return
	}
	if psMsg.OwnerID == "" {
		return
	}

	_ = GetServer().SendToUser(psMsg.OwnerID, "", psMsg.Data)
}

func handleDeviceRequestMessage(msg *redis.Message) {
	var reqMsg struct {
		RequestID  string      `json:"requestId"`
		DeviceCode string      `json:"deviceCode"`
		Action     string      `json:"action"`
		Data       interface{} `json:"data"`
	}
	if err := json.Unmarshal([]byte(msg.Payload), &reqMsg); err != nil {
		flog.Error("设备请求消息解析失败", zap.Error(err))
		return
	}
	if reqMsg.RequestID == "" || reqMsg.DeviceCode == "" {
		return
	}

	err := GetServer().SendToDevice(reqMsg.DeviceCode, MessageAction(reqMsg.Action), map[string]interface{}{
		"requestId": reqMsg.RequestID,
		"data":      reqMsg.Data,
	})

	if err == nil {
		AddForwardedRequest(reqMsg.RequestID)
	}
}

func handleDeviceResponseMessage(msg *redis.Message) {
	var respMsg struct {
		RequestID string          `json:"requestId"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(msg.Payload), &respMsg); err != nil {
		flog.Error("设备响应消息解析失败", zap.Error(err))
		return
	}
	if respMsg.RequestID == "" {
		return
	}

	ResolvePendingRequest(respMsg.RequestID, respMsg.Data)
}
