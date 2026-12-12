package main

import (
	"log"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/source-build/go-fit"

	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	"go.etcd.io/etcd/client/v3"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/config"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/tracing"
	"sourcebuild.cn/code/microservices/system/rpc/internal/server"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	err := fit.NewReadInConfig("rpc/etc/system.yaml", true)
	if err != nil {
		log.Fatalln(err)
	}

	initLogger()
	defer flog.Sync()

	initEtcd()
	defer func() {
		if err := fit.CloseEtcd(); err != nil {
			log.Fatalln(err)
		}
	}()

	if err = config.InitGlobalJsonConfig(true); err != nil {
		log.Fatalln(err)
	}

	tracingShutdown := tracing.Init()
	defer tracingShutdown()

	initRedis()
	defer fit.CloseRedis()
	tracing.RegisterRedis(fit.GetRawRedisClient())

	initMySQL()
	tracing.RegisterGORM(fit.DB)

	initPostgresSQL()
	tracing.RegisterGORM(fit.PG)
	defer func() {
		if err := fit.ClosePostgreSQLClient(); err != nil {
			log.Println("[server]: close postgres db failed,err:", err)
		}
	}()

	server.NewServer()
}

func initLogger() {
	opt := flog.Options{
		LogLevel:          flog.WarnLevel,
		EncoderConfigType: flog.ProductionEncoderConfig,

		Filename:   viper.GetString("logger.filename"),
		MaxSize:    viper.GetInt("logger.maxSize"),
		MaxAge:     viper.GetInt("logger.maxAge"),
		MaxBackups: viper.GetInt("logger.maxBackups"),
		LocalTime:  false,
		Compress:   viper.GetBool("logger.compress"),
	}

	env.Then(env.Development, func() {
		opt.Console = true
	})

	flog.Init(opt)
}

func initEtcd() {
	if err := fit.NewEtcd(clientv3.Config{
		Endpoints: viper.GetStringSlice("etcd.addrs"),
	}); err != nil {
		log.Fatalln("[init fail]: failed to initialize ETCD,err:", err)
	}
}

func initRedis() {
	addr := viper.GetString("redis.addr")
	username := viper.GetString("redis.username")
	pwd := viper.GetString("redis.pwd")
	db := viper.GetInt("redis.db")

	err := fit.NewRedisDefaultClient(addr, username, pwd, db)
	if err != nil {
		log.Fatalln("[init fail]: failed to initialize Redis,err:", err)
	}
}

func initMySQL() {
	opt := flog.Options{
		LogLevel:          flog.InfoLevel,
		EncoderConfigType: flog.ProductionEncoderConfig,
		Filename:          viper.GetString("mysql.log"),
	}

	env.Then(env.Production, func() {
		opt.LogLevel = flog.ErrorLevel
	})

	gormLogger := flog.NewGormLogger(opt)

	gormConfig := &gorm.Config{

		Logger: fit.NewGormZapLogger(gormLogger, fit.GormZapLoggerOption{
			SlowThreshold:             500 * time.Millisecond,
			IgnoreRecordNotFoundError: true,
			DisableColorful:           false,
			CallerPathDepth:           2,
			Structured:                true,
			ParameterizedQueries:      true,
		}),
	}

	err := fit.NewMySQLDefaultClient(fit.MySQLClientOption{
		Username: viper.GetString("mysql.user"),
		Password: viper.GetString("mysql.pass"),
		Protocol: "tcp",
		Address:  viper.GetString("mysql.address"),
		DbName:   viper.GetString("mysql.db"),
		Params:   nil,
		Config:   gormConfig,
	})
	if err != nil {
		log.Fatalln("[init fail]: failed to initialize MySQL,err:", err)
	}

}

func initPostgresSQL() {
	opt := flog.Options{
		LogLevel:          flog.InfoLevel,
		EncoderConfigType: flog.ProductionEncoderConfig,
		Filename:          viper.GetString("postgres.log"),
	}
	env.Then(env.Production, func() {
		opt.LogLevel = flog.ErrorLevel
	})

	gormLogger := flog.NewGormLogger(opt)
	gormConfig := &gorm.Config{
		Logger: fit.NewGormZapLogger(gormLogger, fit.GormZapLoggerOption{
			SlowThreshold:             800 * time.Millisecond,
			IgnoreRecordNotFoundError: true,
			DisableColorful:           false,
			CallerPathDepth:           2,
			Structured:                true,
			ParameterizedQueries:      true,
		}),
	}

	_, err := fit.NewPostgreSQLDefaultClient(fit.PostgreSQLClientOption{
		Username:        viper.GetString("postgres.user"),
		Password:        viper.GetString("postgres.pass"),
		Host:            viper.GetString("postgres.host"),
		Port:            viper.GetString("postgres.port"),
		DbName:          viper.GetString("postgres.db"),
		Params:          nil,
		DisableConnPool: false,
		MaxIdleConns:    15,
		MaxOpenConns:    60,
		ConnMaxLifetime: 1 * time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
		Config:          gormConfig,
	})
	if err != nil {
		log.Fatalln("[init fail]: failed to initialize PostgreSQL,err:", err)
	}
}
