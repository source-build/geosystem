package rediskeys

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/spf13/viper"
	cachekeys "sourcebuild.cn/code/microservices/internal/cache/rediskeys"
)

func remoteKey(kind, id string) string {
	return "{" + cachekeys.Namespace + ":ONLINE:REMOTE}:" + kind + ":" + id
}

func RemoteSessionKey(id string) string { return remoteKey("SESSION", id) }

func RemoteTicketKey(hash string) string { return remoteKey("TICKET", hash) }

func RemoteDeviceKey(code string) string { return remoteKey("DEVICE", code) }

func RemoteSignalChannel() string { return remoteKey("SIGNAL", "ALL") }

func RemoteDeviceChannel() string { return remoteKey("DEVICE_SIGNAL", "ALL") }

func RemoteRateKey(identity string) string {
	digest := sha256.Sum256([]byte(identity))
	return remoteKey("RATE", hex.EncodeToString(digest[:]))
}

func DeviceConnectionsKey() string {
	return strings.Join([]string{cachekeys.Namespace, strings.ToUpper(viper.GetString("service.name")), "CONN", "DEVICES"}, ":")
}
