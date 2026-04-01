package anthropic

import (
	"context"
	"encoding/json"
	"io"

	"github.com/javis/agentx/internal/api"
	"github.com/javis/agentx/internal/api/sse"
)

// rawStreamEvent is the raw JSON structure from Anthropic's streaming API.
type rawStreamEvent struct {
	Type string `json:"type"`

	// message_start
	Message *api.MessageResponse `json:"message,omitempty"`

	// content_block_start
	Index        *int             `json:"index,omitempty"`
	ContentBlock *api.ContentBlock `json:"content_block,omitempty"`

	// content_block_delta
	Delta json.RawMessage `json:"delta,omitempty"`

	// message_delta
	Usage *api.UsageSummary `json:"usage,omitempty"`
}

// processStream reads SSE events from the response body and sends parsed
// StreamEvents to the channel. It closes both the reader and channel when done.
func processStream(ctx context.Context, body io.ReadCloser, ch chan<- api.StreamEvent) {
	defer close(ch)
	defer body.Close()

	parser := sse.NewParser(body)

	for {
		select {
		case <-ctx.Done():
			ch <- api.StreamEvent{Type: "error", Err: ctx.Err()}
			return
		default:
		}

		sseEvent, err := parser.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			ch <- api.StreamEvent{Type: "error", Err: err}
			return
		}

		// Skip ping events and [DONE] marker
		if sseEvent.Name == "ping" || sseEvent.Data == "[DONE]" {
			continue
		}

		event, err := parseAnthropicEvent(sseEvent)
		if err != nil {
			ch <- api.StreamEvent{Type: "error", Err: err}
			return
		}
		if event == nil {
			continue
		}

		select {
		case ch <- *event:
		case <-ctx.Done():
			ch <- api.StreamEvent{Type: "error", Err: ctx.Err()}
			return
		}
	}
}

// parseAnthropicEvent converts a raw SSE event into an api.StreamEvent.
func parseAnthropicEvent(sseEvent *sse.Event) (*api.StreamEvent, error) {
	var raw rawStreamEvent
	if err := json.Unmarshal([]byte(sseEvent.Data), &raw); err != nil {
		return nil, err
	}

	switch raw.Type {
	case "message_start":
		return &api.StreamEvent{
			Type:    "message_start",
			Message: raw.Message,
			Usage:   extractUsage(raw.Message),
		}, nil

	case "content_block_start":
		idx := 0
		if raw.Index != nil {
			idx = *raw.Index
		}
		return &api.StreamEvent{
			Type:  "content_block_start",
			Index: idx,
			Delta: raw.ContentBlock,
		}, nil

	case "content_block_delta":
		idx := 0
		if raw.Index != nil {
			idx = *raw.Index
		}
		var delta api.ContentBlock
		if err := json.Unmarshal(raw.Delta, &delta); err != nil {
			return nil, err
		}
		return &api.StreamEvent{
			Type:  "content_block_delta",
			Index: idx,
			Delta: &delta,
		}, nil

	case "content_block_stop":
		idx := 0
		if raw.Index != nil {
			idx = *raw.Index
		}
		return &api.StreamEvent{
			Type:  "content_block_stop",
			Index: idx,
		}, nil

	case "message_delta":
		var delta struct {
			StopReason string `json:"stop_reason"`
		}
		if err := json.Unmarshal(raw.Delta, &delta); err != nil {
			return nil, err
		}
		return &api.StreamEvent{
			Type:       "message_delta",
			StopReason: delta.StopReason,
			Usage:      raw.Usage,
		}, nil

	case "message_stop":
		return &api.StreamEvent{
			Type: "message_stop",
		}, nil

	default:
		// Unknown event types are silently skipped
		return nil, nil
	}
}

func extractUsage(msg *api.MessageResponse) *api.UsageSummary {
	if msg == nil {
		return nil
	}
	return &msg.Usage
}
