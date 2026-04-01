// Package ollama implements the api.Client interface for the Ollama local API.
package ollama

import (
	"bufio"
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
)

const (
	defaultBaseURL = "http://localhost:11434"
	chatEndpoint   = "/api/chat"
)

// Client communicates with a local Ollama instance.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the Ollama server URL.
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

// NewClient creates a new Ollama API client.
func NewClient(opts ...Option) *Client {
	baseURL := os.Getenv("OLLAMA_HOST")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	c := &Client{
		httpClient: &http.Client{Timeout: 10 * time.Minute},
		baseURL:    baseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ollamaRequest is the Ollama /api/chat request format.
type ollamaRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ollamaResponse is the Ollama /api/chat response format.
type ollamaResponse struct {
	Model           string        `json:"model"`
	Message         ollamaMessage `json:"message"`
	Done            bool          `json:"done"`
	DoneReason      string        `json:"done_reason,omitempty"`
	TotalDuration   int64         `json:"total_duration,omitempty"`
	PromptEvalCount int           `json:"prompt_eval_count,omitempty"`
	EvalCount       int           `json:"eval_count,omitempty"`
}

// Send sends a non-streaming request to Ollama.
func (c *Client) Send(ctx context.Context, req *api.MessageRequest) (*api.MessageResponse, error) {
	oReq := c.convertRequest(req, false)

	body, err := json.Marshal(oReq)
	if err != nil {
		return nil, fmt.Errorf("ollama: encoding request: %w", err)
	}

	httpResp, err := c.doRequest(ctx, body)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, &api.APIError{
			StatusCode: httpResp.StatusCode,
			Message:    fmt.Sprintf("Ollama returned status %d", httpResp.StatusCode),
			Body:       string(respBody),
		}
	}

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("ollama: reading response: %w", err)
	}

	var oResp ollamaResponse
	if err := json.Unmarshal(respBody, &oResp); err != nil {
		return nil, fmt.Errorf("ollama: decoding response: %w", err)
	}

	return convertResponse(&oResp, req.Model), nil
}

// Stream sends a streaming request to Ollama and returns a channel of events.
func (c *Client) Stream(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error) {
	oReq := c.convertRequest(req, true)

	body, err := json.Marshal(oReq)
	if err != nil {
		return nil, fmt.Errorf("ollama: encoding request: %w", err)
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
			Message:    fmt.Sprintf("Ollama returned status %d", httpResp.StatusCode),
			Body:       string(respBody),
		}
	}

	ch := make(chan api.StreamEvent, 32)
	go c.processStream(ctx, httpResp.Body, ch)
	return ch, nil
}

func (c *Client) doRequest(ctx context.Context, body []byte) (*http.Response, error) {
	url := c.baseURL + chatEndpoint
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ollama: creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	return c.httpClient.Do(httpReq)
}

func (c *Client) convertRequest(req *api.MessageRequest, stream bool) *ollamaRequest {
	msgs := make([]ollamaMessage, 0, len(req.Messages)+1)

	if req.System != "" {
		msgs = append(msgs, ollamaMessage{Role: "system", Content: req.System})
	}

	for _, m := range req.Messages {
		text := ""
		for _, block := range m.Content {
			if block.Type == "text" {
				text += block.Text
			}
		}
		msgs = append(msgs, ollamaMessage{Role: m.Role, Content: text})
	}

	return &ollamaRequest{
		Model:    req.Model,
		Messages: msgs,
		Stream:   stream,
	}
}

func convertResponse(oResp *ollamaResponse, model string) *api.MessageResponse {
	stopReason := "end_turn"
	if oResp.DoneReason == "length" {
		stopReason = "max_tokens"
	}

	return &api.MessageResponse{
		ID:         fmt.Sprintf("ollama-%s-%d", model, time.Now().UnixNano()),
		Model:      oResp.Model,
		StopReason: stopReason,
		Content: []api.ContentBlock{
			{Type: "text", Text: oResp.Message.Content},
		},
		Usage: api.UsageSummary{
			InputTokens:  oResp.PromptEvalCount,
			OutputTokens: oResp.EvalCount,
		},
	}
}

// processStream reads NDJSON (newline-delimited JSON) responses from Ollama.
func (c *Client) processStream(ctx context.Context, body io.ReadCloser, ch chan<- api.StreamEvent) {
	defer close(ch)
	defer body.Close()

	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			ch <- api.StreamEvent{Type: "error", Err: ctx.Err()}
			return
		default:
		}

		line := scanner.Text()
		if line == "" {
			continue
		}

		var oResp ollamaResponse
		if err := json.Unmarshal([]byte(line), &oResp); err != nil {
			ch <- api.StreamEvent{Type: "error", Err: err}
			return
		}

		if oResp.Message.Content != "" {
			evt := api.StreamEvent{
				Type: "content_block_delta",
				Delta: &api.ContentBlock{
					Type: "text_delta",
					Text: oResp.Message.Content,
				},
			}
			select {
			case ch <- evt:
			case <-ctx.Done():
				return
			}
		}

		if oResp.Done {
			stopReason := "end_turn"
			if oResp.DoneReason == "length" {
				stopReason = "max_tokens"
			}
			usage := &api.UsageSummary{
				InputTokens:  oResp.PromptEvalCount,
				OutputTokens: oResp.EvalCount,
			}
			ch <- api.StreamEvent{
				Type:       "message_delta",
				StopReason: stopReason,
				Usage:      usage,
			}
			ch <- api.StreamEvent{Type: "message_stop"}
			return
		}
	}

	if err := scanner.Err(); err != nil {
		ch <- api.StreamEvent{Type: "error", Err: err}
	}
}
