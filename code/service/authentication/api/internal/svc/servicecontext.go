package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Config struct {
	RedisClient any
	GormClient  *gorm.DB
}

type ServiceContext struct {
	DB    *gorm.DB
	Redis redis.UniversalClient
}

func NewServiceContext(cfg Config) (ctx *ServiceContext) {
	var redisClient redis.UniversalClient
	if client, ok := cfg.RedisClient.(redis.UniversalClient); ok {
		redisClient = client
	}

	ctx = &ServiceContext{
		DB:    cfg.GormClient,
		Redis: redisClient,
	}
	return ctx
}
