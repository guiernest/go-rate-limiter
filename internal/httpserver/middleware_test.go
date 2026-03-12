package httpserver

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-rate-limiter/internal/limiter"
)

type recordingService struct {
	lastSubject limiter.Subject
	allow       bool
	err         error
}

func (s *recordingService) Allow(_ context.Context, subject limiter.Subject) (bool, error) {
	s.lastSubject = subject
	return s.allow, s.err
}

func TestMiddleware_UsesTokenWhenPresent(t *testing.T) {
	svc := &recordingService{allow: true}
	mw := NewRateLimitMiddleware(svc)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	req := httptest.NewRequest(http.MethodGet, "http://example.com/resource", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("API_KEY", "token-abc")

	rr := httptest.NewRecorder()
	mw.Wrap(next).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if svc.lastSubject.Type != limiter.SubjectToken {
		t.Fatalf("expected SubjectToken, got %v", svc.lastSubject.Type)
	}
	if svc.lastSubject.Value != "token-abc" {
		t.Fatalf("expected token value %q, got %q", "token-abc", svc.lastSubject.Value)
	}
}

func TestMiddleware_UsesIPWhenTokenMissing(t *testing.T) {
	svc := &recordingService{allow: true}
	mw := NewRateLimitMiddleware(svc)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "http://example.com/resource", nil)
	req.RemoteAddr = "203.0.113.10:1234"

	rr := httptest.NewRecorder()
	mw.Wrap(next).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if svc.lastSubject.Type != limiter.SubjectIP {
		t.Fatalf("expected SubjectIP, got %v", svc.lastSubject.Type)
	}
	if svc.lastSubject.Value != "203.0.113.10" {
		t.Fatalf("expected ip value %q, got %q", "203.0.113.10", svc.lastSubject.Value)
	}
}

func TestMiddleware_Returns429AndExactBodyOnReject(t *testing.T) {
	svc := &recordingService{allow: false}
	mw := NewRateLimitMiddleware(svc)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "http://example.com/resource", nil)
	req.RemoteAddr = "203.0.113.10:1234"

	rr := httptest.NewRecorder()
	mw.Wrap(next).ServeHTTP(rr, req)

	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, rr.Code)
	}

	body, _ := io.ReadAll(rr.Body)
	want := "you have reached the maximum number of requests or actions allowed within a certain time frame"
	if string(body) != want {
		t.Fatalf("expected body %q, got %q", want, string(body))
	}
}

