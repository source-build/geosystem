package routes

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"sourcebuild.cn/code/microservices/internal/apireport"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/routes/admingroup"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/routes/featuregroup"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/api/routes/tenantusergroup"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/svc"
)

func Start() {
	fit.NewValidator()
	env.Then(env.Production, func() {
		gin.SetMode(gin.ReleaseMode)
	})

	g := gin.New()
	g.Use(otelgin.Middleware(viper.GetString("service.name")))

	svcCtx := svc.NewServiceContext(svc.Config{
		PGClient:    fit.PG,
		RedisClient: fit.GetRawRedisClient(),
	})
	r := g.Group(viper.GetString("service.name"))
	admingroup.AdminGroup(r, svcCtx)
	tenantusergroup.TenantUserGroup(r, svcCtx)
	featuregroup.FeatureGroup(r, svcCtx)

	apireport.Report(g, viper.GetString("service.name"))
	run(g)
}

func run(g *gin.Engine) {
	port := viper.GetInt("service.port")
	if port == 0 {
		var err error
		port, err = fit.GetFreePort()
		if err != nil {
			log.Fatalln("[api start fail]: failed to obtain idle port,err:", err)
		}
	}

	srv := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: g}
	host := os.Getenv("IP")
	var err error
	if host == "" {
		host, err = fit.GetOutBoundIP()
		if err != nil {
			log.Fatalln("[api start fail]:", err)
		}
	}

	reg, err := fit.NewRegisterService(fit.RegisterOptions{
		Namespace:        os.Getenv("NAMESPACE"),
		ServiceType:      "api",
		Key:              viper.GetString("service.name"),
		IP:               host,
		Port:             strconv.Itoa(port),
		TimeToLive:       10,
		MaxRetryAttempts: 0,
		EtcdConfig:       clientv3.Config{Endpoints: viper.GetStringSlice("etcd.addrs")},
		Logger:           flog.ZapLogger(),
	})
	if err != nil {
		log.Fatalln("[api start fail]: service registration failed,err:", err)
	}
	defer reg.Stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalln("[api start fail]: ListenAndServe failed,err:", err)
		}
	}()
	go func() {
		<-reg.ListenQuit()
		quit <- syscall.SIGINT
	}()

	fmt.Println("[api server] sitebuilder service start successfully port", port)
	<-quit
	if err = srv.Shutdown(context.Background()); err != nil {
		log.Fatalln("[api server]: service close failed,err:", err)
	}
}
