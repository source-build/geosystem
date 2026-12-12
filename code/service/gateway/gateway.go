package main

import (
	"log"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	_ "github.com/spf13/viper/remote"
	"go.etcd.io/etcd/client/v3"
	"sourcebuild.cn/code/microservices/gateway/common/api"
	"sourcebuild.cn/code/microservices/gateway/internal/routes"
	"sourcebuild.cn/code/microservices/internal/config"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/tracing"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	err := fit.NewReadInConfig("etc/gateway.yaml", true)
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

	if err = api.InitFapiClient(); err != nil {
		panic("[init fail]: failed to initialize fapi client,err:" + err.Error())
	}
	defer api.Client.Close()

	if err = config.InitGlobalJsonConfig(); err != nil {
		log.Fatalln(err)
	}

	tracingShutdown := tracing.Init()
	defer tracingShutdown()

	initRedis()
	defer fit.CloseRedis()
	tracing.RegisterRedis(fit.GetRawRedisClient())

	initGRPCClient()

	routes.Start()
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

func initGRPCClient() {
	conf := frpc.RpcClientConf{
		EtcdClient:  fit.EtcdV3Client,
		Namespace:   os.Getenv("NAMESPACE"),
		EnableTrace: true,
		PoolConfig: &frpc.PoolConfig{
			MaxIdleTime:   30 * time.Minute,
			CleanupTicker: 5 * time.Minute,

			ConcurrencyThreshold: 500,

			MaxConnectionsPerID: 10,
			MinConnectionsPerID: 1,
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
