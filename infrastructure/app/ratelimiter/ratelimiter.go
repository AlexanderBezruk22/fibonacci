package ratelimiter

import (
	"context"

	"go.uber.org/ratelimit"
	"google.golang.org/grpc"
)

func RateLimitInterceptor(limiter ratelimit.Limiter) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		limiter.Take()
		return handler(ctx, req)
	}
}

func RateLimitStreamInterceptor(limiter ratelimit.Limiter) grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		limiter.Take()
		return handler(srv, ss)
	}
}
