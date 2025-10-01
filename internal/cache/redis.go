package cache

import (
	"context"
	"errors"
	"fmt"
	"github.com/kstsm/wb-delayed-notifier/internal/config"
	"github.com/redis/go-redis/v9"
	"time"
)

type CacheI interface {
	SetHash(ctx context.Context, key string, fields map[string]interface{}, ttl time.Duration) error
	GetHashField(ctx context.Context, key, field string) (string, error)
	DeleteKey(ctx context.Context, key string) error
	Close() error
}

type Redis struct {
	client *redis.Client
}

func NewRedis(cfg config.Config) *Redis {
	conf := &redis.Options{
		Addr: cfg.Redis.Address,
		DB:   cfg.Redis.DB,
	}
	return &Redis{client: redis.NewClient(conf)}
}

func (r *Redis) SetHash(ctx context.Context, key string, fields map[string]interface{}, ttl time.Duration) error {
	if err := r.client.HSet(ctx, key, fields).Err(); err != nil {
		return fmt.Errorf("failed to HSet: %w", err)
	}

	return nil
}

func (r *Redis) GetHashField(ctx context.Context, key, field string) (string, error) {
	val, err := r.client.HGet(ctx, key, field).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", fmt.Errorf("key or field was not found")
		}
		return "", err
	}

	return val, nil
}

func (r *Redis) DeleteKey(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *Redis) Close() error {
	return r.client.Close()
}
