package implementations

import (
	"context"
	"fibonacci/core/config"
	"strconv"

	fibonacci "fibonacci/proto/codegen/github.com/AlexanderBezruk22/fibonacci/proto/codegen"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FibonacciCalculateService interface {
	GetOrCalculate(ctx context.Context, index string) (string, error)
}

type Logger interface {
	Error(msg string, args ...any)
}

type FibonacciServerService struct {
	fibonacci.UnimplementedFibonacciServiceServer
	calculateService FibonacciCalculateService
	logger           Logger
}

func NewFibonacciServerService(fibonacciCalculateService FibonacciCalculateService, logger Logger) *FibonacciServerService {
	return &FibonacciServerService{calculateService: fibonacciCalculateService, logger: logger}
}

func (fs *FibonacciServerService) Calculate(
	ctx context.Context,
	req *fibonacci.FibonacciRequest,
) (*fibonacci.FibonacciResponse, error) {
	n := req.GetN()
	if n < 0 || int(n) > config.MAX_INDEX {
		fs.logger.Error("gRPC.Calculate: invalid index: ", n)
		return nil, status.Error(codes.InvalidArgument, "invalid index")
	}

	index := strconv.Itoa(int(n))

	result, err := fs.calculateService.GetOrCalculate(ctx, index)
	if err != nil {
		fs.logger.Error("gRPC.Calculate: " + err.Error())
		return nil, status.Error(codes.Internal, "Ошибка при обработке запроса")
	}

	return &fibonacci.FibonacciResponse{
		Result: result,
	}, nil
}
