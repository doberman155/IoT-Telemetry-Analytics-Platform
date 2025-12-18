package retry

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"time"
)

// BackoffConfig holds configuration for exponential backoff
type BackoffConfig struct {
	InitialDelay   time.Duration
	MaxDelay       time.Duration
	MaxRetries     int
	Multiplier     float64
	JitterFraction float64
}

// DefaultBackoffConfig returns a reasonable default configuration
func DefaultBackoffConfig() BackoffConfig {
	return BackoffConfig{
		InitialDelay:   100 * time.Millisecond,
		MaxDelay:       30 * time.Second,
		MaxRetries:     5,
		Multiplier:     2.0,
		JitterFraction: 0.1,
	}
}

// RetryFunc is a function that can be retried
type RetryFunc func(ctx context.Context) error

// WithBackoff retries a function with exponential backoff
func WithBackoff(ctx context.Context, fn RetryFunc, config BackoffConfig, logger *slog.Logger) error {
	var lastErr error
	delay := config.InitialDelay

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// Check if context is already cancelled
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled: %w", ctx.Err())
		default:
		}

		// Try the operation
		err := fn(ctx)
		if err == nil {
			return nil
		}

		lastErr = err
		if attempt == config.MaxRetries {
			break
		}

		// Calculate next delay with exponential backoff and jitter
		nextDelay := calculateBackoff(delay, config)
		if nextDelay > config.MaxDelay {
			nextDelay = config.MaxDelay
		}

		logger.Warn("Retrying operation",
			"attempt", attempt+1,
			"max_retries", config.MaxRetries,
			"delay_ms", nextDelay.Milliseconds(),
			"error", err,
		)

		// Wait with context cancellation support
		select {
		case <-time.After(nextDelay):
		case <-ctx.Done():
			return fmt.Errorf("context cancelled during retry: %w", ctx.Err())
		}

		delay = nextDelay
	}

	return fmt.Errorf("max retries (%d) exceeded: %w", config.MaxRetries, lastErr)
}

// calculateBackoff calculates the next backoff duration with jitter
func calculateBackoff(currentDelay time.Duration, config BackoffConfig) time.Duration {
	// Exponential backoff
	nextDelay := time.Duration(float64(currentDelay) * config.Multiplier)

	// Add jitter
	jitter := time.Duration(rand.Float64() * config.JitterFraction * float64(nextDelay))
	if rand.Intn(2) == 0 {
		nextDelay = nextDelay + jitter
	} else {
		nextDelay = nextDelay - jitter
	}

	return nextDelay
}

// LinearBackoffConfig returns a configuration for linear backoff
func LinearBackoffConfig(step time.Duration) BackoffConfig {
	return BackoffConfig{
		InitialDelay:   step,
		MaxDelay:       step * 10,
		MaxRetries:     5,
		Multiplier:     1.5,
		JitterFraction: 0.1,
	}
}

// AggressiveBackoffConfig returns a configuration for aggressive retries
func AggressiveBackoffConfig() BackoffConfig {
	return BackoffConfig{
		InitialDelay:   50 * time.Millisecond,
		MaxDelay:       5 * time.Second,
		MaxRetries:     10,
		Multiplier:     1.5,
		JitterFraction: 0.2,
	}
}

// ConservativeBackoffConfig returns a configuration for conservative retries
func ConservativeBackoffConfig() BackoffConfig {
	return BackoffConfig{
		InitialDelay:   1 * time.Second,
		MaxDelay:       60 * time.Second,
		MaxRetries:     3,
		Multiplier:     2.0,
		JitterFraction: 0.05,
	}
}
