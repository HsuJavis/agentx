package orchestrator

import "github.com/javis/agentx/pkg/types"

// NewMessageStartEvent creates an event indicating the start of a new message.
func NewMessageStartEvent() types.StreamEvent {
	return types.StreamEvent{Kind: types.EventMessageStart}
}

// NewToolMatchEvent creates an event indicating a tool was matched for execution.
func NewToolMatchEvent(toolName string) types.StreamEvent {
	return types.StreamEvent{Kind: types.EventToolMatch, ToolName: toolName}
}

// NewMessageDeltaEvent creates an event carrying a text delta from the stream.
func NewMessageDeltaEvent(delta string) types.StreamEvent {
	return types.StreamEvent{Kind: types.EventMessageDelta, Delta: delta}
}

// NewToolResultEvent creates an event carrying the result of a tool execution.
func NewToolResultEvent(toolName, result string) types.StreamEvent {
	return types.StreamEvent{Kind: types.EventToolResult, ToolName: toolName, Result: result}
}

// NewPermissionDenialEvent creates an event indicating a tool was denied permission.
func NewPermissionDenialEvent(denial types.PermissionDenial) types.StreamEvent {
	return types.StreamEvent{
		Kind:     types.EventPermissionDenial,
		ToolName: denial.ToolName,
		Result:   denial.Reason,
	}
}

// NewMessageStopEvent creates an event indicating the message stream has stopped.
func NewMessageStopEvent(reason types.StopReason) types.StreamEvent {
	return types.StreamEvent{Kind: types.EventMessageStop, StopReason: reason}
}
