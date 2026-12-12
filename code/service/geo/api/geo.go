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
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/mediaresourcelogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/routes"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/consumer"
	geoservicejob "sourcebuild.cn/code/microservices/geo/internal/servicejob"
	"sourcebuild.cn/code/microservices/geo/internal/specialdiagnosis"
	"sourcebuild.cn/code/microservices/internal/config"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/job"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/internal/tracing"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	err := fit.NewReadInConfig("api/etc/geo.yaml", true)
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

	defer log.Println("[server] service exited")

	initMySQL()
	defer func() {
		if err := fit.CloseMySQLClient(); err != nil {
			log.Println("[server]: close mysql db failed,err:", err)
		}
	}()
	tracing.RegisterGORM(fit.DB)

	initPostgresSQL()
	defer func() {
		if err := fit.ClosePostgreSQLClient(); err != nil {
			log.Println("[server]: close postgres db failed,err:", err)
		}
	}()
	tracing.RegisterGORM(fit.PG)

	initRedis()
	defer fit.CloseRedis()
	tracing.RegisterRedis(fit.GetRawRedisClient())

	initGRPCClient()

	rabbitmq.Init()
	defer consumer.Run()()

	specialWorker := specialdiagnosis.Worker{DB: fit.PG}
	defer specialWorker.Start()()

	jobRegistry := job.NewRegistry()
	if err = jobRegistry.Register(geoservicejob.GeoTestTaskCode, geoservicejob.RunGeoTestTask); err != nil {
		log.Fatalln("[init fail]: failed to register geo test task,err:", err)
	}

	serviceCode := viper.GetString("service.name")
	jobRuntime := job.NewRuntime(
		fit.EtcdV3Client,
		os.Getenv("NAMESPACE"),
		serviceCode,
		jobRegistry,
		nil,
		func(ctx context.Context) (job.Snapshot, error) {
			return geoservicejob.LoadSystemJobSnapshot(ctx, serviceCode)
		},
	)
	if err = jobRuntime.Start(context.Background()); err != nil {
		log.Fatalln("[init fail]: failed to load scheduled jobs from system rpc, please start system rpc service first,err:", err)
	}
	defer jobRuntime.Stop()

	defer mediaresourcelogic.StartOrderSync(fit.EtcdV3Client)()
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
