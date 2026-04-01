package retry

import (
	"math"
	"math/rand"
	"time"
)

const (
	// DefaultBaseDelay is the initial backoff delay.
	DefaultBaseDelay = 1 * time.Second
	// DefaultMaxDelay is the maximum backoff delay.
	DefaultMaxDelay = 60 * time.Second
	// DefaultMaxRetries is the default number of retry attempts.
	DefaultMaxRetries = 3
	// jitterFraction controls the ±25% jitter range.
	jitterFraction = 0.25
)

// Backoff computes exponential backoff with jitter.
type Backoff struct {
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	MaxRetries int
}

// NewBackoff creates a Backoff with default settings.
func NewBackoff() *Backoff {
	return &Backoff{
		BaseDelay:  DefaultBaseDelay,
		MaxDelay:   DefaultMaxDelay,
		MaxRetries: DefaultMaxRetries,
	}
}

// Delay returns the backoff duration for the given attempt (0-indexed).
// The delay is base * 2^attempt, capped at MaxDelay, with ±25% jitter.
func (b *Backoff) Delay(attempt int) time.Duration {
	base := float64(b.BaseDelay)
	exp := math.Pow(2, float64(attempt))
	delay := base * exp
	delay = math.Min(delay, float64(b.MaxDelay))

	// Apply jitter: ±25%
	jitter := delay * jitterFraction * (2*rand.Float64() - 1)
	delay += jitter

	if delay < 0 {
		delay = 0
	}

	return time.Duration(delay)
}

// ShouldRetry returns true if the attempt number has not exceeded MaxRetries.
func (b *Backoff) ShouldRetry(attempt int) bool {
	return attempt < b.MaxRetries
}
