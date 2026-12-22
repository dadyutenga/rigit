package auth

import (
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
	limiter := &RateLimiter{
		attempts: make(map[string]loginAttempt),
		limit:    limit,
		window:   window,
	}
	go limiter.evictLoop()
	return limiter
}

func (l *RateLimiter) Allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.evictLocked(now)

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

func (l *RateLimiter) Limited(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.evictLocked(now)
	attempt, ok := l.attempts[key]
	return ok && now.Before(attempt.windowEnd) && attempt.count >= l.limit
}

func (l *RateLimiter) Fail(key string) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.evictLocked(now)
	attempt, ok := l.attempts[key]
	if !ok || now.After(attempt.windowEnd) {
		l.attempts[key] = loginAttempt{count: 1, windowEnd: now.Add(l.window)}
		return
	}
	attempt.count++
	l.attempts[key] = attempt
}

func (l *RateLimiter) evictLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		l.mu.Lock()
		l.evictLocked(time.Now())
		l.mu.Unlock()
	}
}

func (l *RateLimiter) evictLocked(now time.Time) {
	for key, attempt := range l.attempts {
		if now.After(attempt.windowEnd) {
			delete(l.attempts, key)
		}
	}
}
