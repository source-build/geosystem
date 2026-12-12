package routes

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/sitehost/internal/analytics"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/handler"
	"sourcebuild.cn/code/microservices/sitehost/internal/svc"
)

func Start() {
	baseDomain := overrideEnv("SITE_HOST_BASE_DOMAIN", viper.GetString("service.baseDomain"))
	if baseDomain == "" {
		baseDomain = "sites.example.com"
	}
	address := overrideEnv("SITEHOST_ADDR", viper.GetString("service.addr"))
	if address == "" {
		address = ":18080"
	}
	var collector *analytics.Collector
	viper.SetDefault("analytics.enabled", true)
	if viper.GetBool("analytics.enabled") {
		collector = analytics.New(fit.PG, viper.GetStringSlice("analytics.trustedProxies"))
		defer collector.Close()
	}
	svcCtx := svc.NewServiceContext(svc.Config{
		PGClient: fit.PG, S3Client: oss.Client, Bucket: viper.GetString("storage.s3.bucket"),
		BaseDomain: baseDomain, MediaURL: viper.GetString("storage.s3.url"), Analytics: collector,
	})
	run(address, handler.SiteHandler(svcCtx))
}

func run(address string, h http.Handler) {
	server := &http.Server{Addr: address, Handler: h, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(stop)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(fmt.Errorf("sitehost listen failed: %w", err))
	}
	listenerErr := make(chan error, 1)
	go func() {
		listenerErr <- server.Serve(listener)
	}()
	fmt.Println("[api server] sitehost service start successfully address", listener.Addr().String())
	select {
	case <-stop:
	case err := <-listenerErr:
		if !errors.Is(err, http.ErrServerClosed) {
			panic("sitehost listener stopped")
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		flog.Error("sitehost shutdown failed")
	}
}

func overrideEnv(key, value string) string {
	if envValue := strings.TrimSpace(os.Getenv(key)); envValue != "" {
		return envValue
	}
	return strings.TrimSpace(value)
}
