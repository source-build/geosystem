package grpc

import (
	"crypto/tls"
	"crypto/x509"
	"log"
	"net"
	"os"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
	"sourcebuild.cn/code/microservices/internal/env"
)

func NewServer() *grpc.Server {
	options := []grpc.ServerOption{grpc.StatsHandler(otelgrpc.NewServerHandler())}
	switch viper.GetString("gRPC.tlsType") {
	case "disabled":
		if env.IsProduction() {
			log.Fatalln("[rpc start fail]: gRPC mTLS cannot be disabled in production")
		}
	case "mTLS":
		options = append(options, newServerTLS())
	default:
		log.Fatalln("[rpc start fail]: unsupported gRPC tls type")
	}

	s := grpc.NewServer(options...)

	env.Then(env.Development, func() {
		reflection.Register(s)
	})

	go run(s)
	return s
}

func run(s *grpc.Server) {
	listen, err := net.Listen("tcp", ":0")
	if err != nil {
		log.Fatalln("[rpc start fail]:", err)
	}

	host := os.Getenv("IP")
	if host == "" {
		host, err = fit.GetOutBoundIP()
		if err != nil {
			log.Fatalln("[rpc start fail]:", err)
		}
	}

	reg, err := fit.NewRegisterService(fit.RegisterOptions{
		Namespace:        os.Getenv("NAMESPACE"),
		ServiceType:      "rpc",
		Key:              viper.GetString("service.name"),
		IP:               host,
		Port:             strconv.Itoa(listen.Addr().(*net.TCPAddr).Port),
		TimeToLive:       10,
		MaxRetryAttempts: 0,
		EtcdConfig: clientv3.Config{
			Endpoints: viper.GetStringSlice("etcd.addrs"),
		},
		Logger: flog.ZapLogger(),
	})
	if err != nil {
		log.Fatalln("[rpc start fail]: rpc service registration failed,err:", err)
	}
	defer reg.Stop()

	log.Printf("[rpc server] sitebuilder service start successfully port %d", listen.Addr().(*net.TCPAddr).Port)
	if err = s.Serve(listen); err != nil {
		log.Fatalln("[rpc start fail]: gRPC Serve failed,err:", err)
	}
}

func newServerTLS() grpc.ServerOption {
	cert, err := tls.LoadX509KeyPair(viper.GetString("gRPC.serverCertFile"), viper.GetString("gRPC.serverKeyFile"))
	if err != nil {
		log.Fatalln(err)
	}

	caCert, err := os.ReadFile(viper.GetString("gRPC.serverCaFile"))
	if err != nil {
		log.Fatalln(err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatalln("[rpc start fail]: failed to append ca certs")
	}

	return grpc.Creds(credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
	}))
}
