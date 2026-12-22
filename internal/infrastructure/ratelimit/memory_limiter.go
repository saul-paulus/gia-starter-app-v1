package ratelimit

import (
	"context"
	"sync"
	"time"
)

type window struct {
	count   int
	resetAt time.Time
}

// MemoryLimiter is a fixed-window in-memory rate limiter.
// State is per process instance; multi-instance deployments should replace this
// adapter with a shared store (e.g. Redis) behind middleware.RateLimiter.
type MemoryLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	entries map[string]window
	now     func() time.Time
}

func NewMemoryLimiter(limit int, windowDuration time.Duration) *MemoryLimiter {
	return &MemoryLimiter{
		limit:   limit,
		window:  windowDuration,
		entries: make(map[string]window),
		now:     time.Now,
	}
}

func (l *MemoryLimiter) Allow(_ context.Context, key string) (bool, time.Duration, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	for k, entry := range l.entries {
		if !now.Before(entry.resetAt) {
			delete(l.entries, k)
		}
	}

	entry, exists := l.entries[key]
	if exists && now.Before(entry.resetAt) {
		if entry.count >= l.limit {
			return false, entry.resetAt.Sub(now), nil
		}
		entry.count++
		l.entries[key] = entry
		return true, 0, nil
	}

	l.entries[key] = window{count: 1, resetAt: now.Add(l.window)}
	return true, 0, nil
}
