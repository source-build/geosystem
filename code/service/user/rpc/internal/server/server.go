package server

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.etcd.io/etcd/client/v3"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/user/rpc/internal/logic"
	"sourcebuild.cn/code/microservices/user/rpc/internal/svc"
)

func NewServer() {
	var opts []grpc.ServerOption
	opts = append(opts, newServerTls())
	opts = append(opts, grpc.StatsHandler(otelgrpc.NewServerHandler()))

	s := grpc.NewServer(opts...)
	defer s.GracefulStop()

	svcCtx := svc.NewServiceContext(svc.Config{
		RedisClient: fit.GetRawRedisClient(),
		GormClient:  fit.DB,
		PGClient:    fit.PG,
	})

	userpb.RegisterRenewalLoginServer(s, logic.NewRenewalLoginLogic(svcCtx))
	userpb.RegisterLoginInfoServer(s, logic.NewLoginInfoLogic(svcCtx))
	userpb.RegisterUserInfoServer(s, logic.NewUserInfoLogic(svcCtx))
	userpb.RegisterUserAccountServer(s, logic.NewUserAccountLogic(svcCtx))
	userpb.RegisterUserSettingServer(s, logic.NewUserSettingLogic(svcCtx))
	userpb.RegisterTenantAccountServer(s, logic.NewTenantAccountLogic(svcCtx))
	userpb.RegisterTenantPricingServer(s, logic.NewTenantPricingLogic(svcCtx))
	userpb.RegisterTenantInfoServer(s, logic.NewTenantInfoLogic(svcCtx))
	userpb.RegisterIpLocationServer(s, logic.NewIpLocationLogic(svcCtx))
	userpb.RegisterCloudFolderServer(s, logic.NewCloudFolderLogic(svcCtx))

	env.Then(env.Development, func() {
		reflection.Register(s)
	})

	run(s)
}

func run(rpcServer *grpc.Server) {
	listen, err := net.Listen("tcp", ":0")
	if err != nil {
		log.Fatalln("[start fail]:", err)
	}

	host := os.Getenv("IP")
	if host == "" {
		host, err = fit.GetOutBoundIP()
		if err != nil {
			log.Fatalln("[start fail]:", err)
		}
	}

	port := listen.Addr().(*net.TCPAddr).Port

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
		if err := rpcServer.Serve(listen); err != nil {
			log.Fatalln("[start fail]: Listen Server failed,err:", err)
		}
	}()

	fmt.Println("[server] service start successfully port", port)

	go func() {
		<-reg.ListenQuit()
		quit <- syscall.SIGINT
	}()

	<-quit

	if err = fit.CloseMySQLClient(); err != nil {
		log.Println("[server]: close mysql db failed,err:", err)
	}

	fmt.Println("[server] service exited")
}

func newServerTls() grpc.ServerOption {
	cert, err := tls.LoadX509KeyPair(viper.GetString("gRPC.certFile"), viper.GetString("gRPC.keyFile"))
	if err != nil {
		log.Fatalln(err)
	}

	caCert, err := os.ReadFile(viper.GetString("gRPC.caFile"))
	if err != nil {
		log.Fatalln(err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatalln("failed to append ca certs")
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
	}

	return grpc.Creds(credentials.NewTLS(config))
}
