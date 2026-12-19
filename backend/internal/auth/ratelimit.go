package auth

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type loginAttempt struct {
	count     int
	windowEnd time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	attempts map[string]loginAttempt
	limit    int
	window   time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		attempts: make(map[string]loginAttempt),
		limit:    limit,
		window:   window,
	}
}

func (l *RateLimiter) Allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	attempt, ok := l.attempts[key]
	if !ok || now.After(attempt.windowEnd) {
		l.attempts[key] = loginAttempt{count: 1, windowEnd: now.Add(l.window)}
		return true
	}
	if attempt.count >= l.limit {
		return false
	}
	attempt.count++
	l.attempts[key] = attempt
	return true
}

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
