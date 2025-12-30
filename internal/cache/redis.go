package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Redis struct {
	client *redis.Client
	log    *zap.Logger
}

func NewRedis(addr, password string, log *zap.Logger) *Redis {
	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           0,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		PoolSize:     20,
		MinIdleConns: 5,
	})

	return &Redis{client: rdb, log: log}
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Close() error {
	return r.client.Close()
}

func (r *Redis) Get(ctx context.Context, key string) ([]byte, error) {
	start := time.Now()

	val, err := r.client.Get(ctx, key).Bytes()

	RedisLatency.WithLabelValues("GET").
		Observe(time.Since(start).Seconds())

	if err != nil && err != redis.Nil {
		r.log.Error("redis get failed",
			zap.String("key", key),
			zap.Error(err),
		)
	}

	return val, err
}

func (r *Redis) Set(
	ctx context.Context,
	key string,
	value []byte,
	ttl time.Duration,
) error {
	start := time.Now()

	err := r.client.Set(ctx, key, value, ttl).Err()

	RedisLatency.WithLabelValues("SET").
		Observe(time.Since(start).Seconds())

	if err != nil {
		r.log.Error("redis set failed",
			zap.String("key", key),
			zap.Error(err),
		)
	}

	return err
}

func (r *Redis) Delete(ctx context.Context, key string) error {
	start := time.Now()

	err := r.client.Del(ctx, key).Err()

	RedisLatency.WithLabelValues("DEL").
		Observe(time.Since(start).Seconds())

	if err != nil {
		r.log.Error("redis delete failed",
			zap.String("key", key),
			zap.Error(err),
		)
	}

	return err
}
