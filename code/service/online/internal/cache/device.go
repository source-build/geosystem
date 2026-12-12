package cache

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/online/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/online/models"
)

func SyncDeviceCache(ctx context.Context) error {
	key := rediskeys.DeviceRegistryKey()
	exists, err := fit.RDB.Exists(ctx, key).Result()
	if err != nil {
		flog.Error("同步设备缓存失败：检查Redis key失败", zap.Error(err))
		return err
	}
	if exists == 1 {
		return nil
	}

	var devices []models.Device
	if err := fit.HandleGormQueryError(fit.DB.Select("code, status, machine_code, device_type").Find(&devices).Error); err != nil {
		flog.Error("同步设备缓存失败：查询数据库失败", zap.Error(err))
		return err
	}

	if len(devices) == 0 {
		return nil
	}

	pipe := make(map[string]interface{}, len(devices))
	for i := range devices {
		value, _ := json.Marshal(map[string]interface{}{
			"s":  devices[i].Status,
			"mc": devices[i].MachineCode,
			"dt": devices[i].DeviceType,
		})
		pipe[devices[i].Code] = string(value)
	}

	if len(pipe) > 0 {
		if err := fit.RDB.HSet(ctx, key, pipe).Err(); err != nil {
			flog.Error("同步设备缓存失败：写入Redis失败", zap.Error(err))
			return err
		}
	}

	return nil
}

func CacheDevice(ctx context.Context, device *models.Device) {
	value, _ := json.Marshal(map[string]interface{}{
		"s":  device.Status,
		"mc": device.MachineCode,
		"dt": device.DeviceType,
	})
	fit.RDB.HSet(ctx, rediskeys.DeviceRegistryKey(), device.Code, string(value))
}

type DeviceCacheInfo struct {
	S  uint8  `json:"s"`
	Mc string `json:"mc"`
	Dt uint8  `json:"dt"`
}

func GetDeviceCache(ctx context.Context, deviceCode string) (*DeviceCacheInfo, error) {
	result, err := fit.RDB.HGet(ctx, rediskeys.DeviceRegistryKey(), deviceCode).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}

	if result == "" {
		return nil, nil
	}

	var info DeviceCacheInfo
	if err = json.Unmarshal([]byte(result), &info); err != nil {
		return nil, err
	}
	return &info, nil
}

func UpdateDeviceCache(ctx context.Context, deviceCode string, info *DeviceCacheInfo) {
	value, _ := json.Marshal(map[string]interface{}{
		"s":  info.S,
		"mc": info.Mc,
		"dt": info.Dt,
	})
	fit.RDB.HSet(ctx, rediskeys.DeviceRegistryKey(), deviceCode, string(value))
}

func RemoveDeviceCache(ctx context.Context, deviceCode string) {
	fit.RDB.HDel(ctx, rediskeys.DeviceRegistryKey(), deviceCode)
}
