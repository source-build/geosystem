package svc

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Config struct {
	RedisClient any
	GormClient  *gorm.DB
	PGClient    *gorm.DB
}

type ServiceContext struct {
	DB    *gorm.DB
	Redis redis.UniversalClient
	PG    *gorm.DB
}

func NewServiceContext(cfg Config) (ctx *ServiceContext) {
	var redisClient redis.UniversalClient
	if client, ok := cfg.RedisClient.(redis.UniversalClient); ok {
		redisClient = client
	}

	ctx = &ServiceContext{
		DB:    cfg.GormClient,
		Redis: redisClient,
		PG:    cfg.PGClient,
	}
	return ctx
}
