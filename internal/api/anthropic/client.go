// Package anthropic implements the api.Client interface for the Anthropic Messages API.
package anthropic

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
)

const (
	defaultBaseURL      = "https://api.anthropic.com/v1"
	anthropicVersion    = "2023-06-01"
	messagesEndpoint    = "/messages"
)

// Client communicates with the Anthropic Messages API.
type Client struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
	backoff    *retry.Backoff
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the API base URL.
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

// WithBackoff sets a custom retry backoff configuration.
func WithBackoff(b *retry.Backoff) Option {
	return func(c *Client) {
		c.backoff = b
	}
}

// NewClient creates a new Anthropic API client.
// It reads ANTHROPIC_API_KEY from the environment if apiKey is empty.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("anthropic: API key is required (set ANTHROPIC_API_KEY or pass it directly)")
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

// Send sends a non-streaming message request.
func (c *Client) Send(ctx context.Context, req *api.MessageRequest) (*api.MessageResponse, error) {
	r := *req
	r.Stream = false

	var resp *api.MessageResponse
	err := c.doWithRetry(ctx, &r, func(httpResp *http.Response) error {
		defer httpResp.Body.Close()
		body, err := io.ReadAll(httpResp.Body)
		if err != nil {
			return fmt.Errorf("anthropic: reading response: %w", err)
		}
		resp = &api.MessageResponse{}
		if err := json.Unmarshal(body, resp); err != nil {
			return fmt.Errorf("anthropic: decoding response: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Stream sends a streaming message request and returns a channel of events.
func (c *Client) Stream(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error) {
	r := *req
	r.Stream = true

	httpResp, err := c.sendRequest(ctx, &r)
	if err != nil {
		return nil, err
	}

	if err := checkResponse(httpResp); err != nil {
		httpResp.Body.Close()
		return nil, err
	}

	ch := make(chan api.StreamEvent, 32)
	go processStream(ctx, httpResp.Body, ch)
	return ch, nil
}

// doWithRetry executes a request with retry logic.
func (c *Client) doWithRetry(ctx context.Context, req *api.MessageRequest, handle func(*http.Response) error) error {
	for attempt := 0; ; attempt++ {
		httpResp, err := c.sendRequest(ctx, req)
		if err != nil {
			if !c.backoff.ShouldRetry(attempt) {
				return err
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.backoff.Delay(attempt)):
				continue
			}
		}

		if err := checkResponse(httpResp); err != nil {
			httpResp.Body.Close()
			apiErr, ok := err.(*api.APIError)
			if ok && apiErr.Retryable && c.backoff.ShouldRetry(attempt) {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(c.backoff.Delay(attempt)):
					continue
				}
			}
			return err
		}

		return handle(httpResp)
	}
}

// sendRequest builds and sends the HTTP request.
func (c *Client) sendRequest(ctx context.Context, req *api.MessageRequest) (*http.Response, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("anthropic: encoding request: %w", err)
	}

	url := c.baseURL + messagesEndpoint
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("anthropic: creating request: %w", err)
	}

	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", anthropicVersion)
	httpReq.Header.Set("content-type", "application/json")

	return c.httpClient.Do(httpReq)
}

// checkResponse checks the HTTP response for errors.
func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, _ := io.ReadAll(resp.Body)
	retryable := retry.Classify(resp.StatusCode) == retry.ErrorRetryable

	apiErr := &api.APIError{
		StatusCode: resp.StatusCode,
		Body:       string(body),
		Retryable:  retryable,
	}

	// Try to parse structured error
	var envelope struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Error.Type != "" {
		apiErr.Type = envelope.Error.Type
		apiErr.Message = envelope.Error.Message
	} else {
		apiErr.Message = fmt.Sprintf("API returned status %d", resp.StatusCode)
	}

	return apiErr
}
