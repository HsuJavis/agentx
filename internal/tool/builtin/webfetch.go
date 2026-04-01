package builtin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/javis/agentx/internal/tool"
)

const maxResponseBody = 512 * 1024 // 512KB

type webFetchInput struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

// WebFetchTool fetches content from a URL and returns it as text.
type WebFetchTool struct{}

func (w *WebFetchTool) Name() string { return "WebFetch" }
func (w *WebFetchTool) Description() string {
	return "Fetches content from a URL and returns it as text. Supports HTML pages (converted to readable text), JSON APIs, and plain text."
}

func (w *WebFetchTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"url":{"type":"string"},"headers":{"type":"object","additionalProperties":{"type":"string"}}},"required":["url"]}`)
}

func (w *WebFetchTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in webFetchInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid webfetch input: %w", err)
	}
	if in.URL == "" {
		return &tool.ToolResult{Content: "url is required", IsError: true}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, in.URL, nil)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error creating request: %s", err), IsError: true}, nil
	}
	req.Header.Set("User-Agent", "AgentX/1.0")
	for k, v := range in.Headers {
		req.Header.Set(k, v)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error fetching URL: %s", err), IsError: true}, nil
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, int64(maxResponseBody)+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error reading response: %s", err), IsError: true}, nil
	}
	if len(body) > maxResponseBody {
		body = body[:maxResponseBody]
	}

	contentType := resp.Header.Get("Content-Type")
	var content string

	switch {
	case strings.Contains(contentType, "text/html"):
		content = stripHTML(string(body))
	case strings.Contains(contentType, "application/json"):
		var buf bytes.Buffer
		if err := json.Indent(&buf, body, "", "  "); err != nil {
			// If pretty-print fails, return raw
			content = string(body)
		} else {
			content = buf.String()
		}
	default:
		content = string(body)
	}

	result := fmt.Sprintf("HTTP %d\nContent-Type: %s\n\n%s", resp.StatusCode, contentType, content)
	return &tool.ToolResult{Content: result}, nil
}

var (
	reScript     = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle      = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reTags       = regexp.MustCompile(`<[^>]+>`)
	reWhitespace = regexp.MustCompile(`[ \t]+`)
	reBlankLines = regexp.MustCompile(`\n{3,}`)
)

// stripHTML removes HTML tags and converts common entities to plain text.
func stripHTML(s string) string {
	// Remove script and style tags with content
	s = reScript.ReplaceAllString(s, "")
	s = reStyle.ReplaceAllString(s, "")

	// Remove all HTML tags
	s = reTags.ReplaceAllString(s, " ")

	// Decode common HTML entities
	replacer := strings.NewReplacer(
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", `"`,
		"&#39;", "'",
		"&apos;", "'",
		"&nbsp;", " ",
	)
	s = replacer.Replace(s)

	// Collapse whitespace
	s = reWhitespace.ReplaceAllString(s, " ")
	s = reBlankLines.ReplaceAllString(s, "\n\n")

	return strings.TrimSpace(s)
}
