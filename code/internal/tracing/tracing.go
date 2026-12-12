package tracing

import (
	"context"
	"errors"
	"log"

	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
	"sourcebuild.cn/code/microservices/internal/env"
)

func Init() func() {
	enabled := viper.GetBool("otel.enabled")
	if !enabled {
		return func() {}
	}

	ctx := context.Background()
	var shutdownFuncs []func(context.Context) error

	shutdown := func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}

	handleErr := func(inErr error) {
		log.Fatal("[otel] init failed: ", errors.Join(inErr, shutdown(ctx)))
	}

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	exporter, err := createExporter(ctx)
	if err != nil {
		handleErr(err)
		return func() {}
	}

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithSampler(createSampler()),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(viper.GetString("service.name")),
		)),
	)
	shutdownFuncs = append(shutdownFuncs, tp.Shutdown)
	otel.SetTracerProvider(tp)

	return func() {
		if err = shutdown(ctx); err != nil {
			log.Println("[otel] shutdown failed: ", err)
		}
	}
}

func createExporter(ctx context.Context) (trace.SpanExporter, error) {
	switch viper.GetString("otel.exporter") {
	case "otlp":
		endpoint := viper.GetString("otel.otlp.endpoint")
		if endpoint == "" {
			endpoint = "localhost:4317"
		}
		return otlptracegrpc.New(ctx,
			otlptracegrpc.WithEndpoint(endpoint),
			otlptracegrpc.WithInsecure(),
		)
	default:
		return stdouttrace.New(stdouttrace.WithPrettyPrint())
	}
}

func createSampler() trace.Sampler {
	if env.IsProduction() {
		ratio := viper.GetFloat64("otel.sample_ratio")
		if ratio <= 0 {
			ratio = 0.1
		}
		return trace.ParentBased(trace.TraceIDRatioBased(ratio))
	}
	return trace.AlwaysSample()
}

func RegisterGORM(db *gorm.DB) {
	if !viper.GetBool("otel.enabled") || !viper.GetBool("otel.mysql_enabled") {
		return
	}
	if err := db.Use(tracing.NewPlugin()); err != nil {
		log.Println("[otel] register gorm failed: ", err)
	}
}

func RegisterRedis(rdb any) {
	if !viper.GetBool("otel.enabled") || !viper.GetBool("otel.redis_enabled") {
		return
	}
	if client, ok := rdb.(redis.UniversalClient); ok {
		if err := redisotel.InstrumentTracing(client); err != nil {
			log.Println("[otel] register redis failed: ", err)
		}
	} else {
		log.Println("[otel] unsupported redis client type")
	}
}
