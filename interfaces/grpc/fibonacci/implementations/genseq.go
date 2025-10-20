package implementations

import (
	"fibonacci/core/config"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fibonacci "fibonacci/proto/codegen/github.com/AlexanderBezruk22/fibonacci/proto/codegen"
)

func (fs *FibonacciServerService) GenerateSequence(
	req *fibonacci.FibonacciRequest,
	stream fibonacci.FibonacciService_GenerateSequenceServer,
) error {
	n := int(req.GetN())
	ctx := stream.Context()

	if n < 0 || n > config.MAX_INDEX {
		fs.logger.Error("gRPC.GenerateSequence: invalid index ", n)
		return status.Error(codes.InvalidArgument, "invalid index")
	}

	var currentF string
	var err error

	for i := 0; i <= n; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		currentF = strconv.Itoa(i)

		currentF, err = fs.calculateService.GetOrCalculate(ctx, currentF)
		if err != nil {
			fs.logger.Error("gRPC.GenerateSequence: " + err.Error())
			return status.Errorf(codes.Internal, "Ошибка при получении F_%d: %v", i, err)
		}

		if err = stream.Send(&fibonacci.FibonacciValue{
			Index: uint32(i),
			Value: currentF,
		}); err != nil {
			return err
		}
	}

	return nil
}
