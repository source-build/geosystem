package svc

import (
	"go.etcd.io/etcd/client/v3"
	"gorm.io/gorm"
)

type Config struct {
	GormClient *gorm.DB
	PGClient   *gorm.DB
	EtcdClient *clientv3.Client
}

type ServiceContext struct {
	DB   *gorm.DB
	PG   *gorm.DB
	Etcd *clientv3.Client
}

func NewServiceContext(cfg Config) *ServiceContext {
	return &ServiceContext{
		DB:   cfg.GormClient,
		PG:   cfg.PGClient,
		Etcd: cfg.EtcdClient,
	}
}
