package app

import (
	"fibonacci/core/config"
	"fibonacci/core/prometheus"
	"fibonacci/infrastructure/app/ratelimiter"
	"fibonacci/infrastructure/app/server"
	"fibonacci/infrastructure/logger"
	"fibonacci/interfaces/http"

	"fmt"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	grpcControllers "fibonacci/interfaces/grpc"

	"log"
	"net"
	"os"

	"github.com/redis/go-redis/v9"
	"go.uber.org/ratelimit"
	"google.golang.org/grpc"
)

func Start() {
	config.LoadENV()

	rl := ratelimit.New(config.RPS_LIMIT)

	lis, err := net.Listen("tcp", ":"+config.GRPC_PORT)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		Password: os.Getenv("REDIS_PASSWORD"),
	})

	errorLogger := logger.New(slog.LevelError)
	infoLogger := logger.New(slog.LevelInfo)

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			ratelimiter.TimeoutUnaryInterceptor(time.Duration(config.CONTEXT_TIMEOUT)*time.Second),
			ratelimiter.RateLimitInterceptor(rl),
		),
		grpc.ChainStreamInterceptor(
			ratelimiter.TimeoutStreamInterceptor(time.Duration(config.CONTEXT_TIMEOUT)*time.Second),
			ratelimiter.RateLimitStreamInterceptor(rl),
		),
	)

	ginSrv := server.New()
	engine := ginSrv.Engine()

	promMetrics := prometheus.InitMetrics(engine)

	grpcControllers.RegisterHandlers(
		grpcServer,
		redisClient,
		time.Duration(config.REDIS_TTL),
		promMetrics,
		errorLogger,
	)

	http.RegisterRoutes(
		engine,
		redisClient,
		time.Duration(config.REDIS_TTL),
		promMetrics,
		errorLogger,
	)

	go func() {
		infoLogger.Info("starting grpc server on port ", config.GRPC_PORT)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("grpc server failed to serve: %v", err)
		}
	}()

	go func() {
		infoLogger.Info("starting metrics server on port ", config.METRICS_PORT)
		if err := engine.Run(fmt.Sprintf(":%s", config.METRICS_PORT)); err != nil {
			log.Fatalf("metrics server failed to serve: %v", err)
		}
	}()

	signalChan := make(chan os.Signal, 1)

	signal.Notify(signalChan, syscall.SIGTERM, os.Interrupt)
	<-signalChan

	infoLogger.Info("Shutting down...")
	grpcServer.GracefulStop()
}
