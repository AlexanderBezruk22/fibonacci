package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client     *redis.Client
	expiration time.Duration
}

func New(client *redis.Client, expiration time.Duration) *Cache {
	return &Cache{client: client, expiration: expiration}
}

func (r *Cache) Set(ctx context.Context, key string, value interface{}) error {
	return r.client.Set(ctx, key, value, r.expiration).Err()
}

func (r *Cache) IsExist(ctx context.Context, key string) (bool, error) {
	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}

	return result > 0, nil
}

func (r *Cache) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}
