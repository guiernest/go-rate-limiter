package limiter

import (
	"context"
	"errors"
	"time"

	"go-rate-limiter/internal/config"
)

const (
	blockKeyPrefix = "block:"
	countKeyPrefix = "count:"
)

var ErrBlocked = errors.New("subject is blocked")

type Storage interface {
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)
	IsBlocked(ctx context.Context, key string) (bool, error)
	Block(ctx context.Context, key string, ttl time.Duration) error
}

type Service struct {
	storage   Storage
	rateLimit config.RateLimitConfig
}

func NewService(storage Storage, cfg config.RateLimitConfig) *Service {
	return &Service{
		storage:   storage,
		rateLimit: cfg,
	}
}

type SubjectType int

const (
	SubjectIP SubjectType = iota
	SubjectToken
)

type Subject struct {
	Type  SubjectType
	Value string
}

func (s Subject) key() string {
	switch s.Type {
	case SubjectToken:
		return "token:" + s.Value
	default:
		return "ip:" + s.Value
	}
}

func (s Subject) limit(cfg config.RateLimitConfig) int {
	switch s.Type {
	case SubjectToken:
		return cfg.TokenRequestsPerSecond
	default:
		return cfg.IPRequestsPerSecond
	}
}

func (s *Service) Allow(ctx context.Context, subject Subject) (bool, error) {
	baseKey := subject.key()
	blockKey := blockKeyPrefix + baseKey
	countKey := countKeyPrefix + baseKey

	blocked, err := s.storage.IsBlocked(ctx, blockKey)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, ErrBlocked
	}

	// 1-second sliding window
	const window = time.Second
	current, err := s.storage.Increment(ctx, countKey, window)
	if err != nil {
		return false, err
	}

	limit := subject.limit(s.rateLimit)
	if int(current) > limit {
		if err := s.storage.Block(ctx, blockKey, s.rateLimit.BlockDuration); err != nil {
			return false, err
		}
		return false, ErrBlocked
	}

	return true, nil
}

