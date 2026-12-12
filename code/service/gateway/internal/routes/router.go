package routes

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"sourcebuild.cn/code/microservices/gateway/internal/middleware"
	"sourcebuild.cn/code/microservices/internal/env"
)

func Start() {
	fit.NewValidator()

	env.Then(env.Production, func() {
		gin.SetMode(gin.ReleaseMode)
	})

	g := gin.New()
	g.Use(middleware.JaegerProxy())
	g.Use(otelgin.Middleware(viper.GetString("service.name")))

	if viper.GetBool("otel.enabled") {
		g.Use(middleware.TraceID())
	}
	env.Then(env.Production, func() {
		g.Use(middleware.IPLimit())
	})

	g.Use(middleware.RecoverHandler())
	g.Use(middleware.RouterRule())
	g.Use(middleware.NewAuthMiddleware().Handler())
	g.Use(middleware.ReverseProxy())

	run(g)
}

func run(g *gin.Engine) {
	srv := &http.Server{
		Addr:    ":" + viper.GetString("service.port"),
		Handler: g,
	}
	localhost, err := fit.GetOutBoundIP()
	if err != nil {
		log.Fatalln("[start fail]:", err)
	}

	fmt.Println("[server] service start successfully,", localhost+":"+viper.GetString("service.port"))

	if err = srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalln("[start fail]: ListenAndServe failed,err:", err)
	}

	fmt.Println("[server] service exited")
}
