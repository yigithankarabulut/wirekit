// Package retry provides retry logic utilities.
package retry

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"
)

// BackoffType represents the type of backoff strategy.
type BackoffType int

const (
	// ConstantBackoff uses a constant delay between retries.
	ConstantBackoff BackoffType = iota
	// LinearBackoff increases delay linearly with each retry.
	LinearBackoff
	// ExponentialBackoff doubles the delay with each retry.
	ExponentialBackoff
)

const (
	defaultAttempts = 3
	defaultDelay    = time.Second
	defaultMaxDelay = 30 * time.Second
)

// Builder builds retry configuration.
type Builder struct {
	attempts    int
	delay       time.Duration
	maxDelay    time.Duration
	backoffType BackoffType
	retryIf     func(error) bool
}

// NewBuilder creates a new retry builder with sensible defaults.
func NewBuilder() *Builder {
	return &Builder{
		attempts:    defaultAttempts,
		delay:       defaultDelay,
		maxDelay:    defaultMaxDelay,
		backoffType: ExponentialBackoff,
		retryIf:     func(err error) bool { return err != nil },
	}
}

// WithAttempts sets the maximum number of attempts.
// Default: 3
func (b *Builder) WithAttempts(attempts int) *Builder {
	b.attempts = attempts
	return b
}

// WithDelay sets the initial delay between retries.
// Default: 1 second
func (b *Builder) WithDelay(delay time.Duration) *Builder {
	b.delay = delay
	return b
}

// WithMaxDelay sets the maximum delay between retries.
// Default: 30 seconds
func (b *Builder) WithMaxDelay(maxDelay time.Duration) *Builder {
	b.maxDelay = maxDelay
	return b
}

// WithBackoff sets the backoff strategy.
// Default: ExponentialBackoff
func (b *Builder) WithBackoff(backoffType BackoffType) *Builder {
	b.backoffType = backoffType
	return b
}

// WithRetryIf sets the function that determines if an error should be retried.
func (b *Builder) WithRetryIf(fn func(error) bool) *Builder {
	b.retryIf = fn
	return b
}

// Do executes the operation with retry logic.
func (b *Builder) Do(ctx context.Context, operation func() error) error {
	var lastErr error

	for attempt := 0; attempt < b.attempts; attempt++ {
		if attempt > 0 {
			delay := b.calculateDelay(attempt)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		err := operation()
		if err == nil {
			return nil
		}

		lastErr = err

		if !b.retryIf(err) {
			return err
		}
	}

	return &RetryError{
		Attempts: b.attempts,
		LastErr:  lastErr,
	}
}

// DoWithData executes an operation that returns data with retry logic.
func DoWithData[T any](ctx context.Context, b *Builder, operation func() (T, error)) (T, error) {
	var result T
	var lastErr error

	for attempt := 0; attempt < b.attempts; attempt++ {
		if attempt > 0 {
			delay := b.calculateDelay(attempt)
			select {
			case <-ctx.Done():
				return result, ctx.Err()
			case <-time.After(delay):
			}
		}

		var err error
		result, err = operation()
		if err == nil {
			return result, nil
		}

		lastErr = err

		if !b.retryIf(err) {
			return result, err
		}
	}

	return result, &RetryError{
		Attempts: b.attempts,
		LastErr:  lastErr,
	}
}

func (b *Builder) calculateDelay(attempt int) time.Duration {
	var delay time.Duration

	switch b.backoffType {
	case ConstantBackoff:
		delay = b.delay
	case LinearBackoff:
		delay = b.delay * time.Duration(attempt)
	case ExponentialBackoff:
		delay = b.delay * time.Duration(math.Pow(2, float64(attempt-1)))
	}

	if delay > b.maxDelay {
		delay = b.maxDelay
	}

	return delay
}

// RetryError is returned when all retry attempts fail.
type RetryError struct { //nolint:revive
	Attempts int
	LastErr  error
}

func (e *RetryError) Error() string {
	return "wirekit: operation failed after " + strconv.Itoa(e.Attempts) + " attempts: " + e.LastErr.Error()
}

func (e *RetryError) Unwrap() error {
	return e.LastErr
}

// IsRetryError checks if an error is a RetryError.
func IsRetryError(err error) bool {
	var retryErr *RetryError
	return errors.As(err, &retryErr)
}

// Quick retry functions for common use cases.

// Once tries an operation once with no retries.
func Once(ctx context.Context, operation func() error) error {
	return NewBuilder().WithAttempts(1).Do(ctx, operation)
}

// Twice tries an operation twice.
func Twice(ctx context.Context, operation func() error) error {
	return NewBuilder().WithAttempts(2).Do(ctx, operation)
}

// Times tries an operation n times with default exponential backoff.
func Times(ctx context.Context, n int, operation func() error) error {
	return NewBuilder().WithAttempts(n).Do(ctx, operation)
}

// Forever retries an operation indefinitely until success or context cancellation.
func Forever(ctx context.Context, delay time.Duration, operation func() error) error {
	for {
		err := operation()
		if err == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}
