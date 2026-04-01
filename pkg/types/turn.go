package types

import "time"

type StopReason string

const (
	StopReasonEndTurn        StopReason = "end_turn"
	StopReasonToolUse        StopReason = "tool_use"
	StopReasonMaxTokens      StopReason = "max_tokens"
	StopReasonBudgetExceeded StopReason = "budget_exceeded"
)

type TurnResult struct {
	Message    Message
	StopReason StopReason
	Usage      UsageSummary
	Denials    []PermissionDenial
}

type UsageSummary struct {
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	TotalCost    float64 `json:"total_cost"`
}

func (u UsageSummary) TotalTokens() int {
	return u.InputTokens + u.OutputTokens
}

func (u UsageSummary) Add(other UsageSummary) UsageSummary {
	return UsageSummary{
		InputTokens:  u.InputTokens + other.InputTokens,
		OutputTokens: u.OutputTokens + other.OutputTokens,
		TotalCost:    u.TotalCost + other.TotalCost,
	}
}

type PermissionDenial struct {
	ToolName  string    `json:"tool_name"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
}
