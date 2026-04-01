// Package api defines the core API client interface and types for communicating
// with LLM providers (Anthropic, OpenAI-compatible, Ollama).
package api

import (
	"context"
	"encoding/json"
)

// Client is the unified interface for all LLM provider clients.
type Client interface {
	// Stream sends a message request and returns a channel of streaming events.
	Stream(ctx context.Context, req *MessageRequest) (<-chan StreamEvent, error)

	// Send sends a message request and waits for the complete response.
	Send(ctx context.Context, req *MessageRequest) (*MessageResponse, error)
}

// MessageRequest represents a request to an LLM provider.
type MessageRequest struct {
	Model      string            `json:"model"`
	Messages   []Message         `json:"messages"`
	Tools      []json.RawMessage `json:"tools,omitempty"`
	ToolChoice json.RawMessage   `json:"tool_choice,omitempty"`
	MaxTokens  int               `json:"max_tokens"`
	System     string            `json:"system,omitempty"`
	Stream     bool              `json:"stream"`
}

// Message represents a conversation message.
type Message struct {
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
}

// NewTextMessage creates a message with a single text content block.
func NewTextMessage(role, text string) Message {
	return Message{
		Role:    role,
		Content: []ContentBlock{{Type: "text", Text: text}},
	}
}

// ContentBlock represents a content block within a message.
type ContentBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`

	// Streaming partial JSON for input_json_delta events
	PartialJSON string `json:"partial_json,omitempty"`

	// Tool result fields
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

// MessageResponse represents a complete response from an LLM provider.
type MessageResponse struct {
	ID         string         `json:"id"`
	Content    []ContentBlock `json:"content"`
	Model      string         `json:"model,omitempty"`
	StopReason string         `json:"stop_reason,omitempty"`
	Usage      UsageSummary   `json:"usage"`
}

// UsageSummary tracks token usage for a request/response pair.
type UsageSummary struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
}

// TotalTokens returns the sum of input and output tokens.
func (u UsageSummary) TotalTokens() int {
	return u.InputTokens + u.OutputTokens
}

// StreamEvent represents a single event in a streaming response.
type StreamEvent struct {
	Type       string           `json:"type"`
	Index      int              `json:"index,omitempty"`
	Delta      *ContentBlock    `json:"delta,omitempty"`
	Message    *MessageResponse `json:"message,omitempty"`
	StopReason string           `json:"stop_reason,omitempty"`
	Usage      *UsageSummary    `json:"usage,omitempty"`

	// Err is set if an error occurred during streaming.
	Err error `json:"-"`
}

// APIError represents an error response from an API provider.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Type       string `json:"type,omitempty"`
	Message    string `json:"message"`
	Body       string `json:"body,omitempty"`
	Retryable  bool   `json:"retryable"`
}

func (e *APIError) Error() string {
	if e.Type != "" {
		return e.Type + ": " + e.Message
	}
	return e.Message
}
