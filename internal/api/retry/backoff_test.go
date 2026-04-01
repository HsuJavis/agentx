package retry

import (
	"testing"
	"time"
)

func TestBackoffDelay(t *testing.T) {
	b := &Backoff{
		BaseDelay:  100 * time.Millisecond,
		MaxDelay:   1 * time.Second,
		MaxRetries: 5,
	}

	// Attempt 0: ~100ms (±25%)
	d0 := b.Delay(0)
	if d0 < 75*time.Millisecond || d0 > 125*time.Millisecond {
		t.Errorf("attempt 0 delay %v out of expected range [75ms, 125ms]", d0)
	}

	// Attempt 1: ~200ms (±25%)
	d1 := b.Delay(1)
	if d1 < 150*time.Millisecond || d1 > 250*time.Millisecond {
		t.Errorf("attempt 1 delay %v out of expected range [150ms, 250ms]", d1)
	}

	// Attempt 10: should be capped at MaxDelay (±25%)
	d10 := b.Delay(10)
	if d10 > 1250*time.Millisecond {
		t.Errorf("attempt 10 delay %v exceeds max+jitter", d10)
	}
}

func TestShouldRetry(t *testing.T) {
	b := &Backoff{MaxRetries: 3}

	if !b.ShouldRetry(0) {
		t.Error("should retry on attempt 0")
	}
	if !b.ShouldRetry(2) {
		t.Error("should retry on attempt 2")
	}
	if b.ShouldRetry(3) {
		t.Error("should not retry on attempt 3")
	}
}
