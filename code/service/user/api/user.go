package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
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
	"sourcebuild.cn/code/microservices/internal/config"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/tracing"
	"sourcebuild.cn/code/microservices/user/api/internal/routes"
	"sourcebuild.cn/code/microservices/user/common"
	"sourcebuild.cn/code/microservices/user/common/idgen"
	"sourcebuild.cn/code/microservices/user/consts/bizrole"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
	"sourcebuild.cn/code/microservices/user/internal/job"
	"sourcebuild.cn/code/microservices/user/models"
)

func init() {
	if !env.CheckLegalityFromString(os.Getenv("PROJECT_ENV")) {
		panic("Missing environment variable 'PROJECT_ENV', this is very important. you should define it in the. env file of the service root directory")
	}
}

func main() {
	err := fit.NewReadInConfig("api/etc/user.yaml", true)
	if err != nil {
		panic(err)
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

	if err = config.InitGlobalJsonConfig(); err != nil {
		log.Fatalln(err)
	}

	tracingShutdown := tracing.Init()
	defer tracingShutdown()

	initRedis()
	defer fit.CloseRedis()
	tracing.RegisterRedis(fit.GetRawRedisClient())

	initMySQL()
	tracing.RegisterGORM(fit.DB)

	closePostgres, err := common.InitPostgres()
	if err != nil {
		log.Fatal("初始化 PostgreSQL 失败: ", err)
	}
	defer closePostgres()
	tracing.RegisterGORM(fit.PG)

	initGRPCClient()

	common.InitIp2region()

	rabbitmq.Init()

	job.StartAll()

	oss.InitS3(oss.Config{
		AccessKeyID:     viper.GetString("storage.s3.access_key_id"),
		SecretAccessKey: viper.GetString("storage.s3.access_key_secret"),
		EndpointURL:     viper.GetString("storage.s3.endpoint"),
	})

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
		panic("[init fail]: failed to initialize ETCD,err:" + err.Error())
	}
}

func initRedis() {
	addr := viper.GetString("redis.addr")
	username := viper.GetString("redis.username")
	pwd := viper.GetString("redis.pwd")
	db := viper.GetInt("redis.db")

	err := fit.NewRedisDefaultClient(addr, username, pwd, db)
	if err != nil {
		panic("[init fail]: failed to initialize Redis,err:" + err.Error())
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

func createMySQLRootUser() {
	user := models.User{
		Model: fit.Model{
			ID: 1,
		},
		NickName:       "超级管理员",
		PlatformID:     "1",
		Roles:          bizrole.SuperAdmin,
		Status:         0,
		Identification: 1,
	}
	user.ID = 1
	err := fit.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		pass, err := fit.PasswordHash("123456")
		if err != nil {
			log.Fatalln(err)
			return err
		}

		if err := tx.Create(&models.UserAuth{
			UserID:       user.ID,
			IdentityType: biztype.UserIdentityTypeAdmin,
			Identifier:   "admin",
			Credential:   pass,
		}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		log.Fatalln(err)
	}
}

func createTenant() {
	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		log.Fatalln(err)
	}
	defer authConn.Close()

	err = fit.DB.Transaction(func(tx *gorm.DB) error {
		user := models.User{
			NickName:       "管理员",
			PlatformID:     idgen.GenerateAdminUserPlatformID(),
			Roles:          bizrole.TenantAdmin,
			Status:         0,
			Identification: 0,
			TenantId:       "000000",
			LastLogin:      nil,
		}
		err := tx.Create(&user).Error
		if err != nil {
			return err
		}

		pass, _ := fit.PasswordHash("123456")
		err = tx.Create(&models.UserAuth{
			Credential:   pass,
			Identifier:   "13666666666",
			UserID:       user.ID,
			TenantId:     "000000",
			IdentityType: biztype.UserIdentityTypeTenant,
		}).Error
		if err != nil {
			return err
		}

		tenant := models.Tenant{
			Model: fit.Model{
				ID: 1,
			},
			UserId:          user.ID,
			TenantId:        "000000",
			TenantName:      "源构互联",
			ContactUserName: "演示联系人",
			ContactPhone:    "13800000000",
			CompanyName:     "演示科技有限公司",
			LicenseNumber:   "91000000MA0000000X",
			Address:         "演示地址",
			AccountCount:    0,
			Domain:          "",
			Remark:          "",
			Status:          0,
		}
		err = tx.Create(&tenant).Error
		if err != nil {
			return err
		}

		_, err = authenticationpb.NewRoutePermissionClient(authConn).DistributeRole(context.Background(), &authenticationpb.DistributeRoleRequest{
			Sub:  strconv.Itoa(int(user.ID)),
			Role: bizrole.TenantAdmin,
		})
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println("创建成功")
}
