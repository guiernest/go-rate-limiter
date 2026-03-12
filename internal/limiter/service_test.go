package limiter

import (
	"context"
	"testing"
	"time"

	"go-rate-limiter/internal/config"
)

type memoryStorage struct {
	counts  map[string]int64
	blocked map[string]time.Time
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{
		counts:  make(map[string]int64),
		blocked: make(map[string]time.Time),
	}
}

func (m *memoryStorage) Increment(_ context.Context, key string, _ time.Duration) (int64, error) {
	m.counts[key]++
	return m.counts[key], nil
}

func (m *memoryStorage) IsBlocked(_ context.Context, key string) (bool, error) {
	exp, ok := m.blocked[key]
	if !ok {
		return false, nil
	}
	if time.Now().After(exp) {
		delete(m.blocked, key)
		return false, nil
	}
	return true, nil
}

func (m *memoryStorage) Block(_ context.Context, key string, ttl time.Duration) error {
	m.blocked[key] = time.Now().Add(ttl)
	return nil
}

func TestTokenHasPrecedenceOverIP(t *testing.T) {
	storage := newMemoryStorage()
	cfg := config.RateLimitConfig{
		IPRequestsPerSecond:    1,
		TokenRequestsPerSecond: 3,
		BlockDuration:          time.Minute,
	}
	svc := NewService(storage, cfg)

	ctx := context.Background()

	ipSubject := Subject{Type: SubjectIP, Value: "1.2.3.4"}
	tokenSubject := Subject{Type: SubjectToken, Value: "token-123"}

	// IP should be blocked after 2nd request (limit is 1)
	if allowed, _ := svc.Allow(ctx, ipSubject); !allowed {
		t.Fatal("expected first IP request to be allowed")
	}
	if allowed, _ := svc.Allow(ctx, ipSubject); allowed {
		t.Fatal("expected second IP request to be blocked")
	}

	// Token can still make 3 requests because it has a higher limit
	for i := 0; i < 3; i++ {
		if allowed, _ := svc.Allow(ctx, tokenSubject); !allowed {
			t.Fatalf("expected token request %d to be allowed", i+1)
		}
	}

	// 4th token request should be blocked
	if allowed, _ := svc.Allow(ctx, tokenSubject); allowed {
		t.Fatal("expected 4th token request to be blocked")
	}
}

