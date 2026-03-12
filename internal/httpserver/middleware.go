package httpserver

import (
	"context"
	"net"
	"net/http"
	"strings"

	"go-rate-limiter/internal/limiter"
)

type RateLimitService interface {
	Allow(ctx context.Context, subject limiter.Subject) (bool, error)
}

type RateLimitMiddleware struct {
	service RateLimitService
}

func NewRateLimitMiddleware(service RateLimitService) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		service: service,
	}
}

func (m *RateLimitMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject := subjectFromRequest(r)

		allowed, err := m.service.Allow(r.Context(), subject)
		if err != nil {
			m.reject(w)
			return
		}

		if !allowed {
			m.reject(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (m *RateLimitMiddleware) reject(w http.ResponseWriter) {
	w.WriteHeader(http.StatusTooManyRequests)
	_, _ = w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
}

func subjectFromRequest(r *http.Request) limiter.Subject {
	token := strings.TrimSpace(r.Header.Get("API_KEY"))
	if token != "" {
		return limiter.Subject{
			Type:  limiter.SubjectToken,
			Value: token,
		}
	}

	ip := clientIP(r)
	return limiter.Subject{
		Type:  limiter.SubjectIP,
		Value: ip,
	}
}

func clientIP(r *http.Request) string {
	// Try common proxy headers first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	if xr := r.Header.Get("X-Real-IP"); xr != "" {
		return strings.TrimSpace(xr)
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

