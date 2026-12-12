package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Config GEO RPC 服务依赖配置。
type Config struct {
	PG          *gorm.DB // 企业知识库使用的 PostgreSQL 客户端。
	RedisClient any      // 可选 Redis 客户端。
}

// ServiceContext GEO RPC 服务依赖。
type ServiceContext struct {
	PG    *gorm.DB              // 企业知识库使用的 PostgreSQL 客户端。
	Redis redis.UniversalClient // 可选 Redis 客户端。
}

func NewServiceContext(cfg Config) *ServiceContext {
	var redisClient redis.UniversalClient
	if c, ok := cfg.RedisClient.(redis.UniversalClient); ok {
		redisClient = c
	}

	return &ServiceContext{PG: cfg.PG, Redis: redisClient}
}
