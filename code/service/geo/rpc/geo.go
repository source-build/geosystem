package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/dromara/carbon/v2"
	_ "github.com/joho/godotenv/autoload"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	"go.etcd.io/etcd/client/v3"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/rpc/internal/server"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/tracing"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	err := fit.NewReadInConfig("rpc/etc/geo.yaml", true)
	if err != nil {
		log.Fatalln(err)
	}

	carbon.SetLayout(carbon.DateTimeLayout)
	carbon.SetTimezone(carbon.PRC)
	carbon.SetWeekStartsAt(carbon.Sunday)
	carbon.SetLocale("zh-CN")

	initLogger()
	defer flog.Sync()

	initEtcd()
	defer func() {
		if err := fit.CloseEtcd(); err != nil {
			log.Fatalln(err)
		}
	}()

	initConfig()

	tracingShutdown := tracing.Init()
	defer tracingShutdown()

	initPostgresSQL()
	tracing.RegisterGORM(fit.PG)

	initRedis()
	defer fit.CloseRedis()
	tracing.RegisterRedis(fit.GetRawRedisClient())

	server.NewServer()
}

func initConfig() {
	key := fmt.Sprintf("/%s/config/global.json", os.Getenv("NAMESPACE"))
	res, err := fit.EtcdV3Client.Get(context.Background(), key)
	if err != nil {
		log.Fatalln("[init fail]: failed to initialize createEtcdGlobalConfig,err:", err)
		return
	}

	if res.Count == 0 {
		log.Fatalln("[init fail]: Unable to find system global configuration file,please ensure that initialization has been performed.")
	}

	err = viper.AddRemoteProvider("etcd3", strings.Join(viper.GetStringSlice("etcd.addrs"), ";"), fmt.Sprintf("/%s/config/global.json", os.Getenv("NAMESPACE")))
	if err != nil {
		log.Fatalln("[init fail]: failed to initialize Config,err:", err)
	}

	viper.SetConfigType("json")
	err = viper.ReadRemoteConfig()
	if err != nil {
		log.Fatalln("[init fail]: failed to initialize ReadRemoteConfig,err:", err)
	}

	go func() {
		for {
			time.Sleep(time.Second * 5)
			err = viper.WatchRemoteConfig()
			if err != nil {
				log.Printf("unable to read remote config: %v", err)
				continue
			}
		}
	}()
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
		panic("[init fail]: failed to initialize PostgreSQL,err:" + err.Error())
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

func initEtcd() {
	if err := fit.NewEtcd(clientv3.Config{
		Endpoints: viper.GetStringSlice("etcd.addrs"),
	}); err != nil {
		log.Fatalln("[init fail]: failed to initialize ETCD,err:", err)
	}
}
