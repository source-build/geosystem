package routes

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.etcd.io/etcd/client/v3"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"sourcebuild.cn/code/microservices/internal/apireport"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/system/api/internal/receiver"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

func Start() {
	fit.NewValidator()
	env.Then(env.Production, func() {
		gin.SetMode(gin.ReleaseMode)
	})

	g := gin.New()
	g.Use(otelgin.Middleware(viper.GetString("service.name")))

	r := g.Group(viper.GetString("service.name"))

	svcCtx := svc.NewServiceContext(svc.Config{
		RedisClient: fit.GetRawRedisClient(),
		GormClient:  fit.DB,
		PGClient:    fit.PG,
		EtcdClient:  fit.EtcdV3Client,
	})

	SystemMenuGroup(r, svcCtx)
	SystemRoleGroup(r, svcCtx)
	SystemRoleGrp(r, svcCtx)
	RoleInheritanceGroup(r, svcCtx)
	ApiResourceGroup(r, svcCtx)
	ResourceMappingGroup(r, svcCtx)
	SystemMenuRoleGroup(r, svcCtx)
	DictGroup(r, svcCtx)
	ResourceDirGroup(r, svcCtx)
	SettingsGroup(r, svcCtx)
	FileManageGroup(r, svcCtx)
	LogQueryGroup(r, svcCtx)
	WechatWebGroup(r, svcCtx)
	CustomerServiceGroup(r, svcCtx)
	ApplicationAgreementGroup(r, svcCtx)
	SystemJobGroup(r, svcCtx)
	ServiceStatusGroup(r, svcCtx)
	EtcdKVGroup(r, svcCtx)
	CustomerGroup(r, svcCtx)
	DesktopUpdateAdminGroup(r, svcCtx)
	CustomerNotificationPublisherGroup(r, svcCtx)
	CustomerNotificationGroup(r, svcCtx)
	MainStationGroup(r, svcCtx)

	openRoute := r.Group("openapi")
	DesktopUpdateSubscriptionGroup(openRoute, svcCtx)
	UpdateNotificationReadGroup(openRoute, svcCtx)
	MainStationPromptsGroup(openRoute, svcCtx)
	ReceiveCustomerNotificationGroup(openRoute, svcCtx)

	common := r.Group("common")
	CommonDictGroup(common, svcCtx)
	CommonApplicationAgreementGroup(common, svcCtx)
	CommonCustomerServiceGroup(common, svcCtx)
	CommonSettingsGroup(common, svcCtx)

	apireport.Report(g, viper.GetString("service.name"))

	reportCtx, cancelReports := context.WithCancel(context.Background())
	reportDone := make(chan struct{})
	go func() {
		defer close(reportDone)
		receiver.RunReports(reportCtx, svcCtx.PG)
	}()
	run(g)
	cancelReports()
	<-reportDone
}

func run(g *gin.Engine) {
	port, err := fit.GetFreePort()
	if err != nil {
		log.Fatalln("[start fail]: failed to obtain idle port,err:", err)
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: g,
	}

	host := os.Getenv("IP")
	if host == "" {
		host, err = fit.GetOutBoundIP()
		if err != nil {
			log.Fatalln("[start fail]:", err)
		}
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	if viper.GetString("service.type") == "api" {
		addr = "http://" + addr
	}

	reg, err := fit.NewRegisterService(fit.RegisterOptions{
		Namespace:        os.Getenv("NAMESPACE"),
		ServiceType:      viper.GetString("service.type"),
		Key:              viper.GetString("service.name"),
		IP:               host,
		Port:             strconv.Itoa(port),
		TimeToLive:       10,
		MaxRetryAttempts: 0,
		EtcdConfig: clientv3.Config{
			Endpoints: viper.GetStringSlice("etcd.addrs"),
		},
		Logger: flog.ZapLogger(),
	})
	if err != nil {
		log.Fatalln("[start fail]: service registration failed,err:", err)
	}

	defer reg.Stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		if err = srv.ListenAndServe(); err != nil && !errors.Is(http.ErrServerClosed, err) {
			log.Fatalln("[start fail]: ListenAndServe failed,err:", err)
		}
	}()

	fmt.Println("[server] service start successfully port", port)

	go func() {
		<-reg.ListenQuit()
		quit <- syscall.SIGINT
	}()

	<-quit

	fmt.Println("[server] The service is about to shut down, waiting for all requests to end ...")

	if err = srv.Shutdown(context.Background()); err != nil {
		log.Fatalln("[server]: service close filed,err:", err)
	}

	if err = fit.CloseMySQLClient(); err != nil {
		log.Println("[server]: close mysql db failed,err:", err)
	}
	if err = fit.ClosePostgreSQLClient(); err != nil {
		log.Println("[server]: close postgres db failed,err:", err)
	}

	fmt.Println("[server] service exited")
}
