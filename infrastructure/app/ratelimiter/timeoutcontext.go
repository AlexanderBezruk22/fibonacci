package ratelimiter

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TimeoutUnaryInterceptor(timeout time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		_, ok := ctx.Deadline()

		if !ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}

		resp, err = handler(ctx, req)

		if ctx.Err() == context.DeadlineExceeded {
			return nil, status.Error(codes.DeadlineExceeded, "gRPC operation exceeded server side timeout")
		}

		return resp, err
	}
}

func TimeoutStreamInterceptor(timeout time.Duration) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := ss.Context()
		_, ok := ctx.Deadline()

		if !ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()

			wrappedStream := &serverStreamWrapper{
				ServerStream: ss,
				ctx:          ctx,
			}
			err := handler(srv, wrappedStream)

			if ctx.Err() == context.DeadlineExceeded {
				return status.Error(codes.DeadlineExceeded, "gRPC stream operation exceeded server side timeout")
			}
			return err
		}

		return handler(srv, ss)
	}
}

type serverStreamWrapper struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *serverStreamWrapper) Context() context.Context {
	return w.ctx
}
