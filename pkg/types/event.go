package types

import "encoding/json"

type StreamEventKind int

const (
	EventMessageStart StreamEventKind = iota
	EventCommandMatch
	EventToolMatch
	EventPermissionDenial
	EventMessageDelta
	EventToolResult
	EventMessageStop
)

type StreamEvent struct {
	Kind       StreamEventKind
	Delta      string
	Message    *Message
	StopReason StopReason
	ToolName   string
	ToolID     string
	ToolInput  json.RawMessage
	Result     string
	IsError    bool
	Usage      *UsageSummary
}
