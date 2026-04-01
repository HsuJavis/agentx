// Package openai implements the api.Client interface for OpenAI-compatible APIs.
// It translates between the internal Anthropic-style types and OpenAI's API format,
// making it usable with any OpenAI-compatible endpoint.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/javis/agentx/internal/api"
	"github.com/javis/agentx/internal/api/retry"
	"github.com/javis/agentx/internal/api/sse"
)

const (
	defaultBaseURL       = "https://api.openai.com/v1"
	chatCompletionsPath  = "/chat/completions"
)

// Client communicates with OpenAI-compatible APIs.
type Client struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
	backoff    *retry.Backoff
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the API base URL (for any OpenAI-compatible provider).
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(url, "/")
	}
}

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// NewClient creates a new OpenAI-compatible API client.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("openai: API key is required (set OPENAI_API_KEY or pass it directly)")
	}

	c := &Client{
		httpClient: &http.Client{Timeout: 5 * time.Minute},
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		backoff:    retry.NewBackoff(),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// openaiRequest is the OpenAI chat completions request format.
type openaiRequest struct {
	Model    string          `json:"model"`
	Messages []openaiMessage `json:"messages"`
	Stream   bool            `json:"stream,omitempty"`
	Tools    json.RawMessage `json:"tools,omitempty"`
}

type openaiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// openaiResponse is the OpenAI chat completions response format.
type openaiResponse struct {
	ID      string         `json:"id"`
	Choices []openaiChoice `json:"choices"`
	Usage   openaiUsage    `json:"usage"`
}

type openaiChoice struct {
	Index        int           `json:"index"`
	Message      openaiMsg     `json:"message"`
	Delta        openaiMsg     `json:"delta"`
	FinishReason string        `json:"finish_reason"`
}

type openaiMsg struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

type openaiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Send sends a non-streaming request and converts the response.
func (c *Client) Send(ctx context.Context, req *api.MessageRequest) (*api.MessageResponse, error) {
	oaiReq := c.convertRequest(req, false)

	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, fmt.Errorf("openai: encoding request: %w", err)
	}

	httpResp, err := c.doRequest(ctx, body)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("openai: reading response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, &api.APIError{
			StatusCode: httpResp.StatusCode,
			Message:    fmt.Sprintf("API returned status %d", httpResp.StatusCode),
			Body:       string(respBody),
			Retryable:  retry.Classify(httpResp.StatusCode) == retry.ErrorRetryable,
		}
	}

	var oaiResp openaiResponse
	if err := json.Unmarshal(respBody, &oaiResp); err != nil {
		return nil, fmt.Errorf("openai: decoding response: %w", err)
	}

	return convertResponse(&oaiResp), nil
}

// Stream sends a streaming request and returns a channel of events.
func (c *Client) Stream(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error) {
	oaiReq := c.convertRequest(req, true)

	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, fmt.Errorf("openai: encoding request: %w", err)
	}

	httpResp, err := c.doRequest(ctx, body)
	if err != nil {
		return nil, err
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, &api.APIError{
			StatusCode: httpResp.StatusCode,
			Message:    fmt.Sprintf("API returned status %d", httpResp.StatusCode),
			Body:       string(respBody),
			Retryable:  retry.Classify(httpResp.StatusCode) == retry.ErrorRetryable,
		}
	}

	ch := make(chan api.StreamEvent, 32)
	go c.processStream(ctx, httpResp.Body, ch)
	return ch, nil
}

func (c *Client) doRequest(ctx context.Context, body []byte) (*http.Response, error) {
	url := c.baseURL + chatCompletionsPath
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("openai: creating request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	return c.httpClient.Do(httpReq)
}

func (c *Client) convertRequest(req *api.MessageRequest, stream bool) *openaiRequest {
	msgs := make([]openaiMessage, 0, len(req.Messages)+1)

	if req.System != "" {
		msgs = append(msgs, openaiMessage{Role: "system", Content: req.System})
	}

	for _, m := range req.Messages {
		text := ""
		for _, block := range m.Content {
			if block.Type == "text" {
				text += block.Text
			}
		}
		msgs = append(msgs, openaiMessage{Role: m.Role, Content: text})
	}

	oaiReq := &openaiRequest{
		Model:    req.Model,
		Messages: msgs,
		Stream:   stream,
	}
	if len(req.Tools) > 0 {
		toolsJSON, _ := json.Marshal(req.Tools)
		oaiReq.Tools = toolsJSON
	}
	return oaiReq
}

func convertResponse(oaiResp *openaiResponse) *api.MessageResponse {
	var content []api.ContentBlock
	stopReason := ""

	for _, choice := range oaiResp.Choices {
		if choice.Message.Content != "" {
			content = append(content, api.ContentBlock{
				Type: "text",
				Text: choice.Message.Content,
			})
		}
		if choice.FinishReason != "" {
			stopReason = mapFinishReason(choice.FinishReason)
		}
	}

	return &api.MessageResponse{
		ID:         oaiResp.ID,
		Content:    content,
		StopReason: stopReason,
		Usage: api.UsageSummary{
			InputTokens:  oaiResp.Usage.PromptTokens,
			OutputTokens: oaiResp.Usage.CompletionTokens,
		},
	}
}

func (c *Client) processStream(ctx context.Context, body io.ReadCloser, ch chan<- api.StreamEvent) {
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
			ch <- api.StreamEvent{Type: "message_stop"}
			return
		}
		if err != nil {
			ch <- api.StreamEvent{Type: "error", Err: err}
			return
		}

		if sseEvent.Data == "[DONE]" {
			ch <- api.StreamEvent{Type: "message_stop"}
			return
		}

		var chunk openaiResponse
		if err := json.Unmarshal([]byte(sseEvent.Data), &chunk); err != nil {
			ch <- api.StreamEvent{Type: "error", Err: err}
			return
		}

		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				evt := api.StreamEvent{
					Type: "content_block_delta",
					Delta: &api.ContentBlock{
						Type: "text_delta",
						Text: choice.Delta.Content,
					},
				}
				select {
				case ch <- evt:
				case <-ctx.Done():
					return
				}
			}
			if choice.FinishReason != "" {
				evt := api.StreamEvent{
					Type:       "message_delta",
					StopReason: mapFinishReason(choice.FinishReason),
				}
				select {
				case ch <- evt:
				case <-ctx.Done():
					return
				}
			}
		}
	}
}

// mapFinishReason converts OpenAI finish reasons to Anthropic stop reasons.
func mapFinishReason(reason string) string {
	switch reason {
	case "stop":
		return "end_turn"
	case "length":
		return "max_tokens"
	case "tool_calls", "function_call":
		return "tool_use"
	default:
		return reason
	}
}
