package http

import (
	"fibonacci/core/prometheus"
	redisCache "fibonacci/infrastructure/redis"
	"fibonacci/interfaces/http/fibonacci"
	"fibonacci/service/fibonacciservice"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RegisterRoutes(router *gin.Engine, redis *redis.Client, expiration time.Duration, promStat prometheus.StatMeter, logger *slog.Logger) {
	redisClient := redisCache.New(redis, expiration*time.Hour*24)

	fibSvc := fibonacciservice.NewFibonacciCalculateService(redisClient, promStat)

	fibHandlers := fibonacci.NewHandler(fibSvc, logger)
	router.GET("/fibonacci/:index", fibHandlers.FetchFibonacci)
	router.GET("/fibonacci/sequence/:index", fibHandlers.FetchFibonacciSequence)
}
