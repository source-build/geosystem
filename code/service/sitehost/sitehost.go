package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/routes"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	if err := fit.NewReadInConfig("etc/sitehost.yaml", true); err != nil {
		log.Fatalln(err)
	}
	validateConfig()
	initLogger()
	defer flog.Sync()
	initPostgresSQL()
	defer func() {
		if err := fit.ClosePostgreSQLClient(); err != nil {
			flog.Error("sitehost close postgres db failed")
		}
	}()
	initS3()
	routes.Start()
}

func initLogger() {
	opt := flog.Options{
		LogLevel: flog.WarnLevel, EncoderConfigType: flog.ProductionEncoderConfig,
		Filename: viper.GetString("logger.filename"), MaxSize: viper.GetInt("logger.maxSize"),
		MaxAge: viper.GetInt("logger.maxAge"), MaxBackups: viper.GetInt("logger.maxBackups"),
		LocalTime: false, Compress: viper.GetBool("logger.compress"),
	}
	env.Then(env.Development, func() { opt.Console = true })
	flog.Init(opt)
}

func validateConfig() {
	required := map[string]string{
		"postgres.host":                viper.GetString("postgres.host"),
		"postgres.user":                viper.GetString("postgres.user"),
		"postgres.pass":                viper.GetString("postgres.pass"),
		"postgres.db":                  viper.GetString("postgres.db"),
		"storage.s3.endpoint":          viper.GetString("storage.s3.endpoint"),
		"storage.s3.access_key_id":     viper.GetString("storage.s3.access_key_id"),
		"storage.s3.access_key_secret": viper.GetString("storage.s3.access_key_secret"),
		"storage.s3.bucket":            viper.GetString("storage.s3.bucket"),
	}
	for key, value := range required {
		if strings.TrimSpace(value) == "" || strings.Contains(value, "REPLACE") {
			log.Fatalf("sitehost: config %s is not set in etc/sitehost.yaml", key)
		}
	}
}

func initPostgresSQL() {
	maxIdleConns := viper.GetInt("postgres.maxIdleConns")
	if maxIdleConns <= 0 {
		maxIdleConns = 5
	}
	maxOpenConns := viper.GetInt("postgres.maxOpenConns")
	if maxOpenConns <= 0 {
		maxOpenConns = 20
	}
	connMaxLifetimeMinutes := viper.GetInt("postgres.connMaxLifetimeMinutes")
	if connMaxLifetimeMinutes <= 0 {
		connMaxLifetimeMinutes = 60
	}
	opt := flog.Options{LogLevel: flog.InfoLevel, EncoderConfigType: flog.ProductionEncoderConfig, Filename: viper.GetString("postgres.log")}
	env.Then(env.Production, func() { opt.LogLevel = flog.ErrorLevel })
	gormLogger := flog.NewGormLogger(opt)
	if _, err := fit.NewPostgreSQLDefaultClient(fit.PostgreSQLClientOption{
		Username: viper.GetString("postgres.user"), Password: viper.GetString("postgres.pass"),
		Host: viper.GetString("postgres.host"), Port: viper.GetString("postgres.port"), DbName: viper.GetString("postgres.db"),
		MaxIdleConns: maxIdleConns, MaxOpenConns: maxOpenConns, ConnMaxLifetime: time.Duration(connMaxLifetimeMinutes) * time.Minute,
		Config: &gorm.Config{Logger: fit.NewGormZapLogger(gormLogger, fit.GormZapLoggerOption{
			SlowThreshold: 800 * time.Millisecond, IgnoreRecordNotFoundError: true,
			DisableColorful: false, CallerPathDepth: 2, Structured: true, ParameterizedQueries: true,
		})},
	}); err != nil {
		panic("[init fail]: failed to initialize PostgreSQL")
	}
	sqlDB, err := fit.PG.DB()
	if err != nil {
		panic("[init fail]: failed to obtain PostgreSQL client")
	}
	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = sqlDB.PingContext(pingCtx); err != nil {
		panic("[init fail]: PostgreSQL unavailable")
	}
}

func initS3() {
	oss.InitS3(oss.Config{
		AccessKeyID:     viper.GetString("storage.s3.access_key_id"),
		SecretAccessKey: viper.GetString("storage.s3.access_key_secret"),
		EndpointURL:     viper.GetString("storage.s3.endpoint"),
	})
}
