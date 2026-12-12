package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Config struct {
	PGClient    *gorm.DB
	RedisClient any
}

type ServiceContext struct {
	PG    *gorm.DB
	Redis redis.UniversalClient
}

func NewServiceContext(cfg Config) *ServiceContext {
	var redisClient redis.UniversalClient
	if c, ok := cfg.RedisClient.(redis.UniversalClient); ok {
		redisClient = c
	}

	return &ServiceContext{
		PG:    cfg.PGClient,
		Redis: redisClient,
	}
}
