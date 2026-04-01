package orchestrator

import (
	"errors"
	"fmt"

	"github.com/javis/agentx/pkg/types"
)

var (
	ErrInputBudgetExceeded  = errors.New("input token budget exceeded")
	ErrOutputBudgetExceeded = errors.New("output token budget exceeded")
	ErrCostExceeded         = errors.New("cost budget exceeded")
	ErrMaxTurnsExceeded     = errors.New("max turns exceeded")
)

// BudgetEnforcer checks token/cost limits at the query engine boundary.
type BudgetEnforcer struct {
	MaxInputTokens  int
	MaxOutputTokens int
	MaxTotalCost    float64
	MaxTurns        int
}

// NewBudgetEnforcer creates a budget enforcer with the given limits.
// A zero value for any limit means no limit for that dimension.
func NewBudgetEnforcer(maxInput, maxOutput, maxTurns int, maxCost float64) *BudgetEnforcer {
	return &BudgetEnforcer{
		MaxInputTokens:  maxInput,
		MaxOutputTokens: maxOutput,
		MaxTotalCost:    maxCost,
		MaxTurns:        maxTurns,
	}
}

// Check validates usage and turn count against configured limits.
// Returns a specific error type when a limit is exceeded, or nil if within budget.
func (b *BudgetEnforcer) Check(usage types.UsageSummary, turnCount int) error {
	if b.MaxInputTokens > 0 && usage.InputTokens > b.MaxInputTokens {
		return fmt.Errorf("%w: %d/%d", ErrInputBudgetExceeded, usage.InputTokens, b.MaxInputTokens)
	}
	if b.MaxOutputTokens > 0 && usage.OutputTokens > b.MaxOutputTokens {
		return fmt.Errorf("%w: %d/%d", ErrOutputBudgetExceeded, usage.OutputTokens, b.MaxOutputTokens)
	}
	if b.MaxTotalCost > 0 && usage.TotalCost > b.MaxTotalCost {
		return fmt.Errorf("%w: %.4f/%.4f", ErrCostExceeded, usage.TotalCost, b.MaxTotalCost)
	}
	if b.MaxTurns > 0 && turnCount > b.MaxTurns {
		return fmt.Errorf("%w: %d/%d", ErrMaxTurnsExceeded, turnCount, b.MaxTurns)
	}
	return nil
}
