package seodiagnose

import (
	"github.com/spf13/viper"
	"time"
)

type Config struct {
	OpenSERPURL   string
	QueryTimeout  time.Duration
	TaskTimeout   time.Duration
	QueryInterval time.Duration
	GlobalPending int
	TenantPending int
	UserPending   int
	GlobalHourly  int
	TenantHourly  int
	UserHourly    int
}

func positive(key string, fallback, maximum int) int {
	n := viper.GetInt("seo." + key)
	if n <= 0 {
		return fallback
	}
	if n > maximum {
		return maximum
	}
	return n
}

func Settings() Config {
	return Config{
		OpenSERPURL:   viper.GetString("seo.openserp_url"),
		QueryTimeout:  time.Duration(positive("query_timeout_seconds", 60, 120)) * time.Second,
		TaskTimeout:   time.Duration(positive("task_timeout_seconds", 1800, 3600)) * time.Second,
		QueryInterval: time.Duration(positive("query_interval_ms", 1500, 30000)) * time.Millisecond,
		GlobalPending: positive("global_pending_limit", 100, 1000),
		TenantPending: positive("tenant_pending_limit", 10, 100),
		UserPending:   positive("user_pending_limit", 2, 10),
		GlobalHourly:  positive("global_hourly_limit", 300, 3000),
		TenantHourly:  positive("tenant_hourly_limit", 50, 500),
		UserHourly:    positive("user_hourly_limit", 10, 100),
	}
}
