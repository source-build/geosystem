package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/dromara/carbon/v2"
	_ "github.com/joho/godotenv/autoload"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/config"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/internal/tracing"
	"sourcebuild.cn/code/microservices/online/internal/conn"
	"sourcebuild.cn/code/microservices/online/internal/conn/device"
	onlinegrpc "sourcebuild.cn/code/microservices/online/internal/grpc"
	"sourcebuild.cn/code/microservices/online/internal/routes"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	err := fit.NewReadInConfig("etc/online.yaml", true)
	if err != nil {
		log.Fatalln(err)
	}

	carbon.SetLayout(carbon.DateTimeLayout)
	carbon.SetTimezone(carbon.PRC)
	carbon.SetWeekStartsAt(carbon.Sunday)
	carbon.SetLocale("zh-CN")

	port, err := fit.GetFreePort()
	if err != nil {
		panic(err)
	}
	viper.Set("service.port", port)

	initLogger()
	defer flog.Sync()

	initEtcd()
	defer func() {
		if err := fit.CloseEtcd(); err != nil {
			log.Fatalln(err)
		}
	}()

	if err = config.InitGlobalJsonConfig(); err != nil {
		log.Fatalln(err)
	}

	tracingShutdown := tracing.Init()
	defer tracingShutdown()

	initMySQL()
	tracing.RegisterGORM(fit.DB)

	initRedis()
	defer fit.CloseRedis()
	tracing.RegisterRedis(fit.GetRawRedisClient())

	ctx, cancelConn := context.WithCancel(context.Background())
	defer cancelConn()
	conn.StartPubSubscriber(ctx)

	defer func() {
		codes := conn.GetServer().Shutdown()
		if len(codes) > 0 {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := fit.RDB.HDel(ctx, device.DeviceOnlineKey(), codes...).Err(); err != nil {
				flog.Error("关闭时清理设备Redis缓存失败", zap.Error(err))
			}
			for _, code := range codes {
				if err := fit.RDB.LRem(ctx, device.DeviceOnlineListKey(), 0, code).Err(); err != nil {
					flog.Error("关闭时清理设备列表Redis缓存失败", zap.String("deviceCode", code), zap.Error(err))
				}
			}
			flog.Info("连接服务器已关闭", zap.Int("deviceCount", len(codes)))
		}
	}()

	rabbitmq.Init()

	initGRPCClient()

	grpcSrv := onlinegrpc.NewServer()

	routes.Start()

	if err = fit.CloseMySQLClient(); err != nil {
		log.Println("[server]: close mysql db failed,err:", err)
	}

	grpcSrv.GracefulStop()
}

func initLogger() {
	opt := flog.Options{
		LogLevel:          flog.WarnLevel,
		EncoderConfigType: flog.ProductionEncoderConfig,
		Filename:          viper.GetString("logger.filename"),
		MaxSize:           viper.GetInt("logger.maxSize"),
		MaxAge:            viper.GetInt("logger.maxAge"),
		MaxBackups:        viper.GetInt("logger.maxBackups"),
		LocalTime:         false,
		Compress:          viper.GetBool("logger.compress"),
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
		panic("[init fail]: failed to initialize MySQL,err:" + err.Error())
	}
}

func initGRPCClient() {
	conf := frpc.RpcClientConf{
		EtcdClient:  fit.EtcdV3Client,
		Namespace:   os.Getenv("NAMESPACE"),
		EnableTrace: true,
		PoolConfig: &frpc.PoolConfig{
			MaxIdleTime:          30 * time.Minute,
			CleanupTicker:        5 * time.Minute,
			ConcurrencyThreshold: 500,
			MaxConnectionsPerID:  10,
			MinConnectionsPerID:  1,
		},
	}

	tlsType := viper.GetString("gRPC.tlsType")
	if tlsType == string(frpc.TransportTypeOneWay) {
		conf.TransportType = frpc.TransportTypeOneWay
		conf.CertFile = viper.GetString("gRPC.certFile")
		conf.ServerNameOverride = viper.GetString("gRPC.serverNameOverride")
	}

	if tlsType == string(frpc.TransportTypeMTLS) {
		conf.TransportType = frpc.TransportTypeMTLS
		conf.CertFile = viper.GetString("gRPC.certFile")
		conf.KeyFile = viper.GetString("gRPC.keyFile")
		conf.CAFile = viper.GetString("gRPC.caFile")
		conf.ServerNameOverride = viper.GetString("gRPC.serverNameOverride")
	}

	err := frpc.Init(conf)
	if err != nil {
		panic("[init fail]: failed to initialize gRPC client,err:" + err.Error())
	}
}
