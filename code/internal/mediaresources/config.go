package mediaresources

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const ConfigKey = "media_resources"

type configuration struct {
	Token string `json:"token"`
}

// PlatformPrefix 隔离基础版配置与主系统配置。
func PlatformPrefix() string {
	return "/" + os.Getenv("NAMESPACE") + "/sourcebuild-geo"
}

func settingsKey() string {
	return PlatformPrefix() + "/settings/media-resources"
}

// Token 读取平台 Token，仅供服务端调用。
func Token(ctx context.Context, kv clientv3.KV) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	result, err := kv.Get(ctx, settingsKey())
	if err != nil || len(result.Kvs) == 0 {
		return "", err
	}
	var conf configuration
	if err := json.Unmarshal(result.Kvs[0].Value, &conf); err != nil {
		return "", err
	}
	return conf.Token, nil
}

// SaveToken 保存平台 Token。
func SaveToken(ctx context.Context, kv clientv3.KV, value string) error {
	token := strings.TrimSpace(value)
	raw, ok := strings.CutPrefix(token, "mr_")
	if _, err := hex.DecodeString(raw); !ok || len(raw) != 64 || err != nil {
		return Failure{Status: 400, Message: "请填写主系统签发的媒体资源 Token"}
	}
	data, err := json.Marshal(configuration{Token: token})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, err = kv.Put(ctx, settingsKey(), string(data))
	return err
}
