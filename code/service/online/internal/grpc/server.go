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
	"go.etcd.io/etcd/client/v3"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

func NewServer() *grpc.Server {
	var opts []grpc.ServerOption
	opts = append(opts, newServerTls())
	opts = append(opts, grpc.StatsHandler(otelgrpc.NewServerHandler()))

	s := grpc.NewServer(opts...)

	svcCtx := svc.NewServiceContext(svc.Config{
		GormClient:  fit.DB,
		RedisClient: fit.GetRawRedisClient(),
	})

	onlinepb.RegisterSseServer(s, &SseLogic{svcCtx: svcCtx})
	onlinepb.RegisterDeviceServer(s, &DeviceLogic{svcCtx: svcCtx})

	env.Then(env.Development, func() {
		reflection.Register(s)
	})

	go run(s)

	return s
}

func run(s *grpc.Server) {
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
		ServiceType:      "rpc",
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
		log.Fatalln("[start fail]: rpc service registration failed,err:", err)
	}
	defer reg.Stop()

	log.Printf("[server] gRPC service start successfully port %d", port)

	if err = s.Serve(listen); err != nil {
		log.Fatalln("[start fail]: gRPC Serve failed,err:", err)
	}
}

func newServerTls() grpc.ServerOption {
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
		log.Fatalln("failed to append ca certs")
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
	}

	return grpc.Creds(credentials.NewTLS(config))
}
