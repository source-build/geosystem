package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/config"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/models"
)

type ResourceMappingSyncLogic struct {
	DB  *gorm.DB
	Svc *svc.ServiceContext
}

// SyncResourceMappingsToEtcd 将所有启用的资源映射全量同步到 etcd
func (l *ResourceMappingSyncLogic) SyncResourceMappingsToEtcd() error {
	var items []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Method string `json:"method"`
	}

	err := l.DB.Model(&models.ResourceMapping{}).
		Select("name, path, method").
		Where("type = 2 AND status = 1").
		Order("number DESC").
		Find(&items).Error
	if err != nil {
		return fmt.Errorf("query resource mapping failed: %w", err)
	}

	data, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("marshal resource mapping failed: %w", err)
	}

	key := config.ResourceMappingKey()
	_, err = l.Svc.Etcd.Put(context.Background(), key, string(data))
	if err != nil {
		return fmt.Errorf("etcd put failed: %w", err)
	}

	flog.Info("resource mapping synced to etcd", zap.Int("count", len(items)))
	return nil
}
