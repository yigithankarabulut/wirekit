// Package ratelimit provides rate limiting utilities.
package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Limiter is a rate limiter interface.
type Limiter interface {
	Allow(ctx context.Context, key string) (allowed bool, remaining int, resetAt time.Time)
	Reset(ctx context.Context, key string) error
}

// Builder builds a rate limiter.
type Builder struct {
	rate     int
	interval time.Duration
	prefix   string
}

// NewBuilder creates a new rate limit builder with sensible defaults.
func NewBuilder() *Builder {
	return &Builder{
		rate:     100,
		interval: time.Minute,
		prefix:   "ratelimit:",
	}
}

// WithRate sets the rate limit (requests per interval).
// Default: 100
func (b *Builder) WithRate(rate int, interval time.Duration) *Builder {
	b.rate = rate
	b.interval = interval
	return b
}

// WithKeyPrefix sets the key prefix for distributed rate limiters.
// Default: "ratelimit:"
func (b *Builder) WithKeyPrefix(prefix string) *Builder {
	b.prefix = prefix
	return b
}

// InMemory returns an in-memory rate limiter.
func (b *Builder) InMemory() Limiter {
	return &inMemoryLimiter{
		rate:     b.rate,
		interval: b.interval,
		buckets:  make(map[string]*bucket),
	}
}

// bucket represents a token bucket.
type bucket struct {
	tokens    int
	lastReset time.Time
	mu        sync.Mutex
}

// inMemoryLimiter is an in-memory rate limiter using token bucket algorithm.
type inMemoryLimiter struct {
	rate     int
	interval time.Duration
	buckets  map[string]*bucket
	mu       sync.RWMutex
}

// getBucket gets a bucket for a given key.
func (l *inMemoryLimiter) getBucket(key string) *bucket {
	l.mu.RLock()
	b, exists := l.buckets[key]
	l.mu.RUnlock()

	if exists {
		return b
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// Double check after acquiring write lock
	if b, exists = l.buckets[key]; exists {
		return b
	}

	b = &bucket{
		tokens:    l.rate,
		lastReset: time.Now(),
	}
	l.buckets[key] = b
	return b
}

// Allow checks if an action is allowed.
func (l *inMemoryLimiter) Allow(_ context.Context, key string) (allowed bool, remaining int, resetAt time.Time) {
	b := l.getBucket(key)
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()

	// Reset bucket if interval has passed
	if now.Sub(b.lastReset) >= l.interval {
		b.tokens = l.rate
		b.lastReset = now
	}

	resetAt = b.lastReset.Add(l.interval)

	if b.tokens > 0 {
		b.tokens--
		return true, b.tokens, resetAt
	}

	return false, 0, resetAt
}

// Reset resets a bucket for a given key.
func (l *inMemoryLimiter) Reset(_ context.Context, key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.buckets, key)
	return nil
}

// SlidingWindow is a sliding window rate limiter interface.
type SlidingWindow interface {
	Allow(_ context.Context, key string) (allowed bool, remaining int)
	Reset(_ context.Context, key string) error
}

// NewSlidingWindow creates a new sliding window rate limiter.
func NewSlidingWindow(rate int, window time.Duration) SlidingWindow {
	return &slidingWindowLimiter{
		rate:    rate,
		window:  window,
		windows: make(map[string]*windowData),
	}
}

type windowData struct {
	timestamps []time.Time
	mu         sync.Mutex
}

type slidingWindowLimiter struct {
	rate    int
	window  time.Duration
	windows map[string]*windowData
	mu      sync.RWMutex
}

func (l *slidingWindowLimiter) getWindow(key string) *windowData {
	l.mu.RLock()
	w, exists := l.windows[key]
	l.mu.RUnlock()

	if exists {
		return w
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if w, exists = l.windows[key]; exists {
		return w
	}

	w = &windowData{
		timestamps: make([]time.Time, 0),
	}
	l.windows[key] = w
	return w
}

// Allow checks if an action is allowed.
func (l *slidingWindowLimiter) Allow(_ context.Context, key string) (allowed bool, remaining int) {
	w := l.getWindow(key)
	w.mu.Lock()
	defer w.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-l.window)

	// Remove expired timestamps
	validTimestamps := make([]time.Time, 0, len(w.timestamps))
	for _, ts := range w.timestamps {
		if ts.After(windowStart) {
			validTimestamps = append(validTimestamps, ts)
		}
	}
	w.timestamps = validTimestamps

	remaining = l.rate - len(w.timestamps)

	if len(w.timestamps) >= l.rate {
		return false, 0
	}

	w.timestamps = append(w.timestamps, now)
	return true, remaining - 1
}

// Reset resets a window for a given key.
func (l *slidingWindowLimiter) Reset(_ context.Context, key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.windows, key)
	return nil
}

// FixedWindow creates a fixed window rate limiter.
func FixedWindow(rate int, window time.Duration) Limiter {
	return NewBuilder().WithRate(rate, window).InMemory()
}

// PerSecond creates a rate limiter for n requests per second.
func PerSecond(n int) Limiter {
	return NewBuilder().WithRate(n, time.Second).InMemory()
}

// PerMinute creates a rate limiter for n requests per minute.
func PerMinute(n int) Limiter {
	return NewBuilder().WithRate(n, time.Minute).InMemory()
}

// PerHour creates a rate limiter for n requests per hour.
func PerHour(n int) Limiter {
	return NewBuilder().WithRate(n, time.Hour).InMemory()
}
