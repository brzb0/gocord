package rest

import (
	"strconv"
	"sync"
	"time"
)

// bucket holds rate limit state for one Discord bucket.
type bucket struct {
	mu        sync.Mutex
	limit     int
	remaining int
	resetAt   time.Time
}

func (b *bucket) take() time.Duration {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if b.remaining <= 0 && now.Before(b.resetAt) {
		return time.Until(b.resetAt)
	}
	if b.remaining > 0 {
		b.remaining--
	}
	return 0
}

func (b *bucket) update(limit, remaining int, resetAfter float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.limit = limit
	b.remaining = remaining
	if resetAfter > 0 {
		b.resetAt = time.Now().Add(time.Duration(resetAfter * float64(time.Second)))
	}
}

// limiter tracks per-bucket and global rate limits.
type limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	global  time.Time
}

func newLimiter() *limiter { return &limiter{buckets: map[string]*bucket{}} }

func (l *limiter) bucketFor(key string) *bucket {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{remaining: 1}
		l.buckets[key] = b
	}
	return b
}

func (l *limiter) waitGlobal() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return time.Until(l.global)
}

func (l *limiter) setGlobal(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.global = time.Now().Add(d)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func atof(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
