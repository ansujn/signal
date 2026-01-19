package indicators

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cacher interface {
	Get(ctx context.Context, key string) (float64, bool)
	Set(ctx context.Context, key string, value float64, ttl time.Duration) error
}

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string, password string, db int) *RedisCache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisCache{client: rdb}
}

func (r *RedisCache) Get(ctx context.Context, key string) (float64, bool) {
	val, err := r.client.Get(ctx, key).Float64()
	if err == redis.Nil {
		return 0, false
	}
	if err != nil {
		// Log error in real app
		return 0, false
	}
	return val, true
}

func (r *RedisCache) Set(ctx context.Context, key string, value float64, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// GenerateKey helper
func GenerateKey(symbol, timeframe, indicator string) string {
	return fmt.Sprintf("ind:%s:%s:%s", symbol, timeframe, indicator)
}
