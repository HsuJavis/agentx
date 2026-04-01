package orchestrator

import (
	"sync"

	"github.com/javis/agentx/pkg/types"
)

// UsageTracker accumulates token usage across turns.
type UsageTracker struct {
	mu      sync.Mutex
	input   int
	output  int
	cost    float64
}

// NewUsageTracker creates a new zero-valued usage tracker.
func NewUsageTracker() *UsageTracker {
	return &UsageTracker{}
}

// Add records token usage from a single turn.
func (t *UsageTracker) Add(input, output int, cost float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.input += input
	t.output += output
	t.cost += cost
}

// Summary returns a snapshot of the accumulated usage.
func (t *UsageTracker) Summary() types.UsageSummary {
	t.mu.Lock()
	defer t.mu.Unlock()
	return types.UsageSummary{
		InputTokens:  t.input,
		OutputTokens: t.output,
		TotalCost:    t.cost,
	}
}

// Reset zeroes out all accumulated usage.
func (t *UsageTracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.input = 0
	t.output = 0
	t.cost = 0
}
