package svc

import (
	"github.com/redis/go-redis/v9"
	"go.etcd.io/etcd/client/v3"
	"gorm.io/gorm"
)

type Config struct {
	RedisClient any
	GormClient  *gorm.DB
	PGClient    *gorm.DB
	EtcdClient  *clientv3.Client
}

type ServiceContext struct {
	DB    *gorm.DB
	PG    *gorm.DB
	Redis redis.UniversalClient
	Etcd  *clientv3.Client
}

func NewServiceContext(cfg Config) *ServiceContext {
	var redisClient redis.UniversalClient
	if client, ok := cfg.RedisClient.(redis.UniversalClient); ok {
		redisClient = client
	}

	return &ServiceContext{
		DB:    cfg.GormClient,
		PG:    cfg.PGClient,
		Redis: redisClient,
		Etcd:  cfg.EtcdClient,
	}
}
