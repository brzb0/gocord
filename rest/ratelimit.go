package rest

import (
	"strconv"
	"sync"
	"time"
)

// maxBuckets bounds limiter memory: high-cardinality routes
// (message deletes, invite codes, interaction tokens) must not
// grow the map forever.
const maxBuckets = 2000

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

func (b *bucket) expired(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Purely time-based: a bucket untouched for a minute is stale,
	// regardless of its last remaining count.
	return !now.Before(b.resetAt.Add(time.Minute))
}

// limiter tracks per-bucket and global rate limits.
type limiter struct {
	mu      sync.RWMutex
	buckets map[string]*bucket
	global  time.Time
}

func newLimiter() *limiter { return &limiter{buckets: map[string]*bucket{}} }

func (l *limiter) bucketFor(key string) *bucket {
	l.mu.RLock()
	b, ok := l.buckets[key]
	l.mu.RUnlock()
	if ok {
		return b
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if b, ok := l.buckets[key]; ok {
		return b
	}
	if len(l.buckets) >= maxBuckets {
		l.evictLocked()
	}
	b = &bucket{remaining: 1}
	l.buckets[key] = b
	return b
}

// evictLocked drops stale buckets. Caller must hold l.mu for writing.
func (l *limiter) evictLocked() {
	now := time.Now()
	for k, b := range l.buckets {
		if b.expired(now) {
			delete(l.buckets, k)
		}
	}
	// Still severely over budget (sustained hot traffic, not stale
	// entries): drop arbitrary entries to cap memory. Time-based expiry
	// above handles the common case, so this is a last resort.
	for k := range l.buckets {
		if len(l.buckets) < 2*maxBuckets {
			break
		}
		delete(l.buckets, k)
		if len(l.buckets) < maxBuckets {
			break
		}
	}
}

func (l *limiter) waitGlobal() time.Duration {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return time.Until(l.global)
}

func (l *limiter) setGlobal(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.global = time.Now().Add(d)
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

func atof(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
