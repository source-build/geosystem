package svc

import (
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/sitehost/internal/analytics"
)

type Config struct {
	PGClient   *gorm.DB
	S3Client   *s3.Client
	Bucket     string
	BaseDomain string
	MediaURL   string
	Analytics  *analytics.Collector
}

type ServiceContext struct {
	PG         *gorm.DB
	S3         *s3.Client
	Bucket     string
	BaseDomain string
	MediaURL   string
	Analytics  *analytics.Collector
}

func NewServiceContext(cfg Config) *ServiceContext {
	return &ServiceContext{
		PG: cfg.PGClient, S3: cfg.S3Client, Bucket: cfg.Bucket,
		BaseDomain: cfg.BaseDomain, MediaURL: cfg.MediaURL, Analytics: cfg.Analytics,
	}
}
