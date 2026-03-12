package redisstorage

import (
	"context"
	"time"

	"go-rate-limiter/internal/config"

	"github.com/redis/go-redis/v9"
)

type Client interface {
	Incr(ctx context.Context, key string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	Exists(ctx context.Context, keys ...string) *redis.IntCmd
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.BoolCmd
	Close() error
}

type Storage struct {
	client Client
}

func NewClient(cfg config.RedisConfig) Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
}

func NewStorage(client Client) *Storage {
	return &Storage{client: client}
}

func (s *Storage) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	count, err := s.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	if count == 1 {
		if _, err := s.client.Expire(ctx, key, window).Result(); err != nil {
			return 0, err
		}
	}

	return count, nil
}

func (s *Storage) IsBlocked(ctx context.Context, key string) (bool, error) {
	exists, err := s.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (s *Storage) Block(ctx context.Context, key string, ttl time.Duration) error {
	_, err := s.client.SetNX(ctx, key, "1", ttl).Result()
	return err
}

