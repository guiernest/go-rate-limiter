package limiter

import (
	"context"
	"testing"
	"time"

	"go-rate-limiter/internal/config"
)

type spyStorage struct {
	// keyed by count key
	counts map[string]int64

	blocked    map[string]bool
	blockCalls []blockCall

	incrErr   error
	isBlkErr  error
	blockErr  error
}

type blockCall struct {
	key string
	ttl time.Duration
}

func newSpyStorage() *spyStorage {
	return &spyStorage{
		counts:  make(map[string]int64),
		blocked: make(map[string]bool),
	}
}

func (s *spyStorage) Increment(_ context.Context, key string, _ time.Duration) (int64, error) {
	if s.incrErr != nil {
		return 0, s.incrErr
	}
	s.counts[key]++
	return s.counts[key], nil
}

func (s *spyStorage) IsBlocked(_ context.Context, key string) (bool, error) {
	if s.isBlkErr != nil {
		return false, s.isBlkErr
	}
	return s.blocked[key], nil
}

func (s *spyStorage) Block(_ context.Context, key string, ttl time.Duration) error {
	if s.blockErr != nil {
		return s.blockErr
	}
	s.blocked[key] = true
	s.blockCalls = append(s.blockCalls, blockCall{key: key, ttl: ttl})
	return nil
}

func TestService_Allow_AllowsWithinLimit(t *testing.T) {
	st := newSpyStorage()
	svc := NewService(st, config.RateLimitConfig{
		IPRequestsPerSecond:    2,
		TokenRequestsPerSecond: 2,
		BlockDuration:          5 * time.Minute,
	})

	ctx := context.Background()
	subject := Subject{Type: SubjectIP, Value: "1.2.3.4"}

	for i := 0; i < 2; i++ {
		allowed, err := svc.Allow(ctx, subject)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !allowed {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}
}

func TestService_Allow_BlocksAfterExceedingLimitAndSetsTTL(t *testing.T) {
	st := newSpyStorage()
	blockTTL := 7 * time.Minute
	svc := NewService(st, config.RateLimitConfig{
		IPRequestsPerSecond:    1,
		TokenRequestsPerSecond: 1,
		BlockDuration:          blockTTL,
	})

	ctx := context.Background()
	subject := Subject{Type: SubjectIP, Value: "1.2.3.4"}

	if allowed, err := svc.Allow(ctx, subject); err != nil || !allowed {
		t.Fatalf("expected first request allowed, allowed=%v err=%v", allowed, err)
	}

	allowed, err := svc.Allow(ctx, subject)
	if allowed {
		t.Fatal("expected second request to be blocked")
	}
	if err != ErrBlocked {
		t.Fatalf("expected ErrBlocked, got %v", err)
	}

	if len(st.blockCalls) != 1 {
		t.Fatalf("expected 1 block call, got %d", len(st.blockCalls))
	}
	if st.blockCalls[0].ttl != blockTTL {
		t.Fatalf("expected block ttl %v, got %v", blockTTL, st.blockCalls[0].ttl)
	}
}

func TestService_Allow_RejectsImmediatelyWhenAlreadyBlocked(t *testing.T) {
	st := newSpyStorage()
	svc := NewService(st, config.RateLimitConfig{
		IPRequestsPerSecond:    100,
		TokenRequestsPerSecond: 100,
		BlockDuration:          time.Minute,
	})

	ctx := context.Background()
	subject := Subject{Type: SubjectToken, Value: "t-1"}

	// Mark as blocked beforehand
	st.blocked["block:"+subject.key()] = true

	allowed, err := svc.Allow(ctx, subject)
	if allowed {
		t.Fatal("expected blocked subject to be rejected")
	}
	if err != ErrBlocked {
		t.Fatalf("expected ErrBlocked, got %v", err)
	}
}

