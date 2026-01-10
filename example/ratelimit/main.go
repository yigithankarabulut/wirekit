// Package main demonstrates rate limiting functionality.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/yigithankarabulut/wirekit"
	"github.com/yigithankarabulut/wirekit/ratelimit"
)

// TokenBucketExample demonstrates token bucket rate limiter.
func TokenBucketExample(ctx context.Context) {
	fmt.Println("\n--- Token Bucket Rate Limiter ---")

	// 5 requests per 2 seconds
	limiter := wirekit.RateLimit().
		WithRate(5, 2*time.Second).
		InMemory()

	userKey := "user:123"

	for i := 1; i <= 8; i++ {
		allowed, remaining, resetAt := limiter.Allow(ctx, userKey)
		status := "✓ allowed"
		if !allowed {
			status = "✗ blocked"
		}
		fmt.Printf("  Request %d: %s (remaining: %d, reset: %v)\n",
			i, status, remaining, time.Until(resetAt).Round(time.Millisecond))
	}
}

// SlidingWindowExample demonstrates sliding window rate limiter.
func SlidingWindowExample(ctx context.Context) {
	fmt.Println("\n--- Sliding Window Rate Limiter ---")

	// 3 requests per 1 second sliding window
	slidingLimiter := ratelimit.NewSlidingWindow(3, time.Second)

	apiKey := "api:key:456"

	for i := 1; i <= 5; i++ {
		allowed, remaining := slidingLimiter.Allow(ctx, apiKey)
		status := "✓ allowed"
		if !allowed {
			status = "✗ blocked"
		}
		fmt.Printf("  Request %d: %s (remaining: %d)\n", i, status, remaining)
	}
}

// QuickRateLimiters demonstrates quick rate limiter functions.
func QuickRateLimiters(ctx context.Context) {
	fmt.Println("\n--- Quick Rate Limiters ---")

	// Per-second limiter
	perSecond := ratelimit.PerSecond(10)
	allowed, remaining, _ := perSecond.Allow(ctx, "test")
	fmt.Printf("  PerSecond(10): allowed=%v, remaining=%d\n", allowed, remaining)

	// Per-minute limiter
	perMinute := ratelimit.PerMinute(100)
	allowed, remaining, _ = perMinute.Allow(ctx, "test")
	fmt.Printf("  PerMinute(100): allowed=%v, remaining=%d\n", allowed, remaining)

	// Per-hour limiter
	perHour := ratelimit.PerHour(1000)
	allowed, remaining, _ = perHour.Allow(ctx, "test")
	fmt.Printf("  PerHour(1000): allowed=%v, remaining=%d\n", allowed, remaining)

	// Fixed window
	fixedWindow := ratelimit.FixedWindow(50, 30*time.Second)
	allowed, remaining, _ = fixedWindow.Allow(ctx, "test")
	fmt.Printf("  FixedWindow(50, 30s): allowed=%v, remaining=%d\n", allowed, remaining)
}

// RateLimitByKey demonstrates rate limiting by different keys.
func RateLimitByKey(ctx context.Context) {
	fmt.Println("\n--- Rate Limiting by Different Keys ---")

	apiLimiter := ratelimit.PerMinute(5)

	// Each key has its own bucket
	keys := []string{"user:1", "user:2", "ip:192.168.1.1"}

	for _, key := range keys {
		for i := 0; i < 3; i++ {
			allowed, remaining, _ := apiLimiter.Allow(ctx, key)
			fmt.Printf("  %s request %d: allowed=%v, remaining=%d\n",
				key, i+1, allowed, remaining)
		}
	}
}

// ResetRateLimits demonstrates resetting rate limits.
func ResetRateLimits(ctx context.Context) {
	fmt.Println("\n--- Resetting Rate Limits ---")

	resetLimiter := ratelimit.PerSecond(2)
	testKey := "reset-test"

	// Use up the limit
	resetLimiter.Allow(ctx, testKey)
	resetLimiter.Allow(ctx, testKey)
	allowed, _, _ := resetLimiter.Allow(ctx, testKey)
	fmt.Printf("  After 3 requests: allowed=%v\n", allowed)

	// Reset the key
	if err := resetLimiter.Reset(ctx, testKey); err != nil {
		wirekit.Error("failed to reset rate limit")
	}
	allowed, remaining, _ := resetLimiter.Allow(ctx, testKey)
	fmt.Printf("  After reset: allowed=%v, remaining=%d\n", allowed, remaining)
}

// RateLimitRecovery demonstrates rate limit recovery after window expires.
func RateLimitRecovery(ctx context.Context) {
	fmt.Println("\n--- Rate Limit Recovery ---")

	recoveryLimiter := ratelimit.PerSecond(2)
	recoveryKey := "recovery-test"

	// Exhaust the limit
	for i := 0; i < 3; i++ {
		allowed, _, _ := recoveryLimiter.Allow(ctx, recoveryKey)
		fmt.Printf("  Request %d: allowed=%v\n", i+1, allowed)
	}

	// Wait for reset
	fmt.Println("  Waiting 1 second for reset...")
	time.Sleep(1100 * time.Millisecond)

	// Should be allowed again
	allowed, remaining, _ := recoveryLimiter.Allow(ctx, recoveryKey)
	fmt.Printf("  After waiting: allowed=%v, remaining=%d\n", allowed, remaining)
}

func main() {
	wirekit.Log(wirekit.Zap).WithLevel("info").Init()

	ctx := context.Background()

	TokenBucketExample(ctx)
	SlidingWindowExample(ctx)
	QuickRateLimiters(ctx)
	RateLimitByKey(ctx)
	ResetRateLimits(ctx)
	RateLimitRecovery(ctx)

	wirekit.Info("rate limit example completed")
}
