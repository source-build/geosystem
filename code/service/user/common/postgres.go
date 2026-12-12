package common

import (
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/env"
)

// InitPostgres 初始化 API 和 RPC 共用的云文件元数据数据库。
func InitPostgres() (func() error, error) {
	opt := flog.Options{
		LogLevel:          flog.InfoLevel,
		EncoderConfigType: flog.ProductionEncoderConfig,
		Filename:          viper.GetString("postgres.log"),
	}
	env.Then(env.Production, func() { opt.LogLevel = flog.ErrorLevel })

	return fit.NewPostgreSQLDefaultClient(fit.PostgreSQLClientOption{
		Username:        viper.GetString("postgres.user"),
		Password:        viper.GetString("postgres.pass"),
		Host:            viper.GetString("postgres.host"),
		Port:            viper.GetString("postgres.port"),
		DbName:          viper.GetString("postgres.db"),
		MaxIdleConns:    15,
		MaxOpenConns:    60,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
		Config: &gorm.Config{Logger: fit.NewGormZapLogger(flog.NewGormLogger(opt), fit.GormZapLoggerOption{
			SlowThreshold:             500 * time.Millisecond,
			IgnoreRecordNotFoundError: true,
			CallerPathDepth:           2,
			Structured:                true,
			ParameterizedQueries:      true,
		})},
	})
}
