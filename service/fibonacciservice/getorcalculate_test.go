package fibonacciservice

import (
	"context"
	"errors"
	"fibonacci/core/prometheus"
	"fmt"
	"strconv"
	"sync"
	"testing"
	// Импорты для зависимостей, которые используются в service.go
	// (context, fmt, math/big, strconv уже были в service.go)
)

// --- Заглушки для зависимостей (Должны совпадать с внешними интерфейсами) ---

// Заглушка для ошибки domainerrors.InvalidIndex
var InvalidIndex = errors.New("domainerrors: invalid index")

// Заглушка для интерфейса prometheus.StatMeter и его констант
type StatMeter interface {
	CountEvent(subsystem, event string)
}

const (
	FibonacciCacheHit  = "cache_hit"
	FibonacciCacheMiss = "cache_miss"
)

type MockPromStat struct {
	Counts map[string]int
	mu     sync.RWMutex
}

func NewMockPromStat() *MockPromStat {
	return &MockPromStat{Counts: make(map[string]int)}
}

func (m *MockPromStat) CountEvent(system string, event prometheus.Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := prometheus.Event(system) + "_" + event
	m.Counts[string(key)]++
}

type MockCache struct {
	SetFn     func(ctx context.Context, key string, value interface{}) error
	GetFn     func(ctx context.Context, key string) (string, error)
	IsExistFn func(ctx context.Context, key string) (bool, error)
	mu        sync.RWMutex
	data      map[string]string
}

func NewConcurrentMockCache(initialData map[string]string) *MockCache {
	return &MockCache{
		data: initialData,
		SetFn: func(ctx context.Context, key string, value interface{}) error {
			c := ctx.Value("caller_id").(int)
			m := ctx.Value("mode").(string)

			_ = c
			_ = m
			return nil
		},
	}
}

func (m *MockCache) Set(ctx context.Context, key string, value interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value.(string)
	return nil
}
func (m *MockCache) Get(ctx context.Context, key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if val, ok := m.data[key]; ok {
		return val, nil
	}
	return "", errors.New("key not found")
}
func (m *MockCache) IsExist(ctx context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.data[key]
	return ok, nil
}

func TestGetOrCalculate_Concurrent(t *testing.T) {
	const numRoutines = 100
	const targetIndex = "5"
	const expectedValue = "5"

	mockPromStat := NewMockPromStat()
	mockCache := NewConcurrentMockCache(make(map[string]string))

	fs := NewFibonacciCalculateService(mockCache, mockPromStat)

	var wg sync.WaitGroup
	errCh := make(chan error, numRoutines)

	t.Logf("Запускаем %d конкурентных запросов для индекса %s...", numRoutines, targetIndex)

	for i := 0; i < numRoutines; i++ {
		wg.Add(1)
		go func(callerID int) {
			defer wg.Done()

			ctx := context.WithValue(context.Background(), "caller_id", callerID)
			ctx = context.WithValue(ctx, "mode", "CONCURR")

			val, err := fs.GetOrCalculate(ctx, targetIndex)

			if err != nil {
				errCh <- fmt.Errorf("горутина %d: ошибка %w", callerID, err)
				return
			}

			if val != expectedValue {
				errCh <- fmt.Errorf("горутина %d: ожидалось %s, получено %s", callerID, expectedValue, val)
			}

		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("Конкурентная ошибка: %v", err)
	}

	totalHits := mockPromStat.Counts["fibonacci_"+FibonacciCacheHit]
	totalMisses := mockPromStat.Counts["fibonacci_"+FibonacciCacheMiss]

	t.Logf("Результаты: Хитов: %d, Миссов: %d, Всего запросов: %d", totalHits, totalMisses, totalHits+totalMisses)

	if totalMisses > 2 {
		t.Errorf("❌ ОБНАРУЖЕНА ВОЗМОЖНАЯ ГОНКА ИЛИ ЛИШНИЙ РАСЧЕТ: Ожидалось максимум 1 CacheMiss, получено %d", totalMisses)
	}

	if totalHits < numRoutines-2 {
		t.Errorf("❌ СЛИШКОМ МАЛО ХИТОВ: Ожидалось минимум %d CacheHits, получено %d", numRoutines-1, totalHits)
	}

	mockCache.mu.RLock()
	finalCachedValue, ok := mockCache.data[targetIndex]
	mockCache.mu.RUnlock()

	if !ok || finalCachedValue != expectedValue {
		t.Errorf("Кэш не содержит ожидаемого значения %s", expectedValue)
	}

}

func TestCalculateFibonacci(t *testing.T) {
	cache := &MockCache{}
	promStat := NewMockPromStat()
	fs := NewFibonacciCalculateService(cache, promStat)

	tests := []struct {
		n    int
		want string
	}{
		{0, "0"},
		{1, "1"},
		{2, "1"},
		{6, "8"},
		{10, "55"},
		{93, "12200160415121876738"},
	}

	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.n), func(t *testing.T) {
			got := fs.calculateFibonacci(tt.n)
			if got != tt.want {
				t.Errorf("calculateFibonacci(%d) = %s; want %s", tt.n, got, tt.want)
			}
		})
	}
}

func TestGetOrCalculate(t *testing.T) {
	mockPromStat := NewMockPromStat()

	t.Run("CacheMiss_Success_Single", func(t *testing.T) {
		mockPromStat.Counts = make(map[string]int) // Сброс счетчиков
		mockCache := &MockCache{
			data:      make(map[string]string),
			IsExistFn: func(ctx context.Context, key string) (bool, error) { return false, nil },
			SetFn: func(ctx context.Context, key string, value interface{}) error {
				if key != "7" || value != "13" {
					t.Fatalf("Set вызван с неверными данными: %s, %s", key, value)
				}
				return nil
			},
		}

		fs := NewFibonacciCalculateService(mockCache, mockPromStat)
		got, err := fs.GetOrCalculate(context.Background(), "7")

		if err != nil {
			t.Fatalf("GetOrCalculate вернула ошибку: %v", err)
		}
		if got != "13" {
			t.Errorf("Ожидалось '13', получено '%s'", got)
		}
		// Проверка метрики (Cache Miss)
		if mockPromStat.Counts["fibonacci_"+FibonacciCacheMiss] != 1 {
			t.Errorf("Ожидался CacheMiss=1, получено %d", mockPromStat.Counts["fibonacci_"+FibonacciCacheMiss])
		}
	},
	)
}

func TestCalculateSequence(t *testing.T) {
	mockPromStat := NewMockPromStat()

	t.Run("CalculateSequence_Success", func(t *testing.T) {
		mockCache := &MockCache{
			data:      make(map[string]string),
			IsExistFn: func(ctx context.Context, key string) (bool, error) { return false, nil }, // Всегда Miss
			SetFn:     func(ctx context.Context, key string, value interface{}) error { return nil },
		}

		fs := NewFibonacciCalculateService(mockCache, mockPromStat)
		result, err := fs.CalculateSequence(context.Background(), "5")

		if err != nil {
			t.Fatalf("CalculateSequence вернула ошибку: %v", err)
		}

		expectedSeq := map[string]string{
			"0": "0",
			"1": "1",
			"2": "1",
			"3": "2",
			"4": "3",
			"5": "5",
		}

		if len(result) != len(expectedSeq) {
			t.Fatalf("Ожидалась длина последовательности %d, получено %d", len(expectedSeq), len(result))
		}
		for k, v := range expectedSeq {
			if result[k] != v {
				t.Errorf("Ожидалось [%s]=%s, получено [%s]=%s", k, v, k, result[k])
			}
		}
	})

	t.Run("InvalidNIndex_Error", func(t *testing.T) {
		fs := NewFibonacciCalculateService(&MockCache{}, mockPromStat)
		_, err := fs.CalculateSequence(context.Background(), "invalid_number")

		if err == nil {
			t.Fatal("Ожидалась ошибка парсинга индекса N, получено nil")
		}
		expectedErrPrefix := "FibonacciCalculateService.CalculateSequence: failed to convert index to int:"
		if err.Error()[:len(expectedErrPrefix)] != expectedErrPrefix {
			t.Errorf("Ожидалась ошибка с префиксом '%s', получена '%v'", expectedErrPrefix, err)
		}
	})

}
