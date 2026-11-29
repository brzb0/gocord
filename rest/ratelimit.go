package rest

import (
	"math"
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

// maxBucketWait bounds how far ahead a bucket reset may be pinned.
// A far-future Reset/Reset-After header must not stall a route for
// hours; Discord sends seconds-scale values.
const maxBucketWait = 300 * time.Second

func validDelay(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0) && f > 0 && f < 1e12
}

func (b *bucket) update(limit, remaining *int, resetAfter, resetEpoch float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Only overwrite fields whose headers were present; missing headers
	// must not clobber the last known-good state with zeros.
	if limit != nil {
		b.limit = *limit
	}
	if remaining != nil {
		b.remaining = *remaining
	}
	now := time.Now()
	if validDelay(resetAfter) {
		b.resetAt = now.Add(time.Duration(resetAfter * float64(time.Second)))
	} else if validDelay(resetEpoch) {
		sec, frac := math.Modf(resetEpoch)
		b.resetAt = time.Unix(int64(sec), int64(frac*1e9))
	}
	if b.resetAt.After(now.Add(maxBucketWait)) {
		b.resetAt = now.Add(maxBucketWait)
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
