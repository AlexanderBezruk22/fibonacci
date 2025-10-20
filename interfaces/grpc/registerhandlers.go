package grpc

import (
	"fibonacci/core/prometheus"
	redisCache "fibonacci/infrastructure/redis"
	"fibonacci/interfaces/grpc/fibonacci/implementations"
	"fibonacci/service/fibonacciservice"
	"log/slog"
	"time"

	fibonacciControllers "fibonacci/proto/codegen/github.com/AlexanderBezruk22/fibonacci/proto/codegen"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

func RegisterHandlers(grpcServer *grpc.Server, redis *redis.Client, expiration time.Duration, promStat prometheus.StatMeter, logger *slog.Logger) {

	redisClient := redisCache.New(redis, expiration*time.Hour*24)
	fibonacciService := fibonacciservice.NewFibonacciCalculateService(redisClient, promStat)

	fibonacciServer := implementations.NewFibonacciServerService(fibonacciService, logger)

	fibonacciControllers.RegisterFibonacciServiceServer(grpcServer, fibonacciServer)
}
