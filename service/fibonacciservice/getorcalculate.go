package fibonacciservice

import (
	"context"
	"fibonacci/core/domainerrors"
	"fibonacci/core/prometheus"
	"fmt"
	"math/big"
	"strconv"
)

type Cache interface {
	Set(ctx context.Context, key string, value interface{}) error
	Get(ctx context.Context, key string) (string, error)
	IsExist(ctx context.Context, key string) (bool, error)
}

type FibonacciCalculateService struct {
	cache    Cache
	promStat prometheus.StatMeter
}

func NewFibonacciCalculateService(cache Cache, promStat prometheus.StatMeter) *FibonacciCalculateService {
	return &FibonacciCalculateService{cache: cache, promStat: promStat}
}

func (fs *FibonacciCalculateService) CalculateSequence(ctx context.Context, index string) (map[string]string, error) {
	var currentF string
	n, err := strconv.Atoi(index)
	if err != nil {
		return nil, fmt.Errorf("FibonacciCalculateService.CalculateSequence: failed to convert index to int: %v", err)
	}

	seq := make(map[string]string, n)

	for i := 0; i <= n; i++ {
		currentF, err = fs.GetOrCalculate(ctx, strconv.Itoa(i))
		if err != nil {
			return nil, fmt.Errorf("FibonacciCalculateService.CalculateSequence: failed to calculate sequence: %v", err)
		}

		seq[strconv.Itoa(i)] = currentF
	}

	return seq, nil
}

func (fs *FibonacciCalculateService) GetOrCalculate(ctx context.Context, index string) (string, error) {
	exist, err := fs.cache.IsExist(ctx, index)
	if err != nil {
		return "", fmt.Errorf("FibonacciCalculateService.GetOrCalculate: failed to check if index %s exists: %w", index, err)
	}

	if exist {
		fs.promStat.CountEvent("fibonacci", prometheus.FibonacciCacheHit)
		return fs.cache.Get(ctx, index)
	}

	intIndex, err := strconv.Atoi(index)
	if err != nil {
		return "", domainerrors.InvalidIndex
	}

	value := fs.calculateFibonacci(intIndex)

	err = fs.cache.Set(context.Background(), index, value)
	fs.promStat.CountEvent("fibonacci", prometheus.FibonacciCacheMiss)
	if err != nil {
		return "", fmt.Errorf("FibonacciCalculateService.GetOrCalculate: failed to insert into cache: %w", err)
	}

	return value, nil
}

func (fs *FibonacciCalculateService) calculateFibonacci(n int) string {
	if n <= 0 {
		return "0"
	}
	if n == 1 {
		return "1"
	}

	a := big.NewInt(0)
	b := big.NewInt(1)

	for i := 2; i <= n; i++ {
		c := new(big.Int).Add(a, b)

		a.Set(b)
		b.Set(c)
	}

	return b.String()
}
