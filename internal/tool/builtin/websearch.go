package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/javis/agentx/internal/tool"
)

type webSearchInput struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"` // default 5, max 10
}

// WebSearchTool searches the web and returns results with titles, URLs, and snippets.
type WebSearchTool struct{}

func (w *WebSearchTool) Name() string { return "WebSearch" }
func (w *WebSearchTool) Description() string {
	return "Searches the web and returns a list of results with titles, URLs, and snippets."
}

func (w *WebSearchTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"query":{"type":"string"},"limit":{"type":"integer"}},"required":["query"]}`)
}

func (w *WebSearchTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in webSearchInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid websearch input: %w", err)
	}
	if in.Query == "" {
		return &tool.ToolResult{Content: "query is required", IsError: true}, nil
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 5
	}
	if limit > 10 {
		limit = 10
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	searchURL := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(in.Query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error creating request: %s", err), IsError: true}, nil
	}
	req.Header.Set("User-Agent", "AgentX/1.0")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error performing search: %s", err), IsError: true}, nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxResponseBody)))
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error reading search results: %s", err), IsError: true}, nil
	}

	results := parseSearchResults(string(body), limit)

	if len(results) == 0 {
		return &tool.ToolResult{Content: fmt.Sprintf("No results found for %q", in.Query)}, nil
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "Results for %q:\n", in.Query)
	for i, r := range results {
		fmt.Fprintf(&buf, "\n%d. %s\n   URL: %s\n   %s\n", i+1, r.title, r.url, r.snippet)
	}

	return &tool.ToolResult{Content: buf.String()}, nil
}

type searchResult struct {
	title   string
	url     string
	snippet string
}

var (
	reResultBlock = regexp.MustCompile(`(?is)<a[^>]+class="result__a"[^>]*href="([^"]*)"[^>]*>(.*?)</a>`)
	reSnippet     = regexp.MustCompile(`(?is)<a[^>]+class="result__snippet"[^>]*>(.*?)</a>`)
	reResultDiv   = regexp.MustCompile(`(?is)<div[^>]+class="[^"]*result[_ ]results[_ ]result[^"]*"[^>]*>.*?</div>`)
)

// parseSearchResults extracts results from DuckDuckGo HTML search page.
func parseSearchResults(html string, limit int) []searchResult {
	// Split by result blocks
	linkMatches := reResultBlock.FindAllStringSubmatch(html, limit*2)
	snippetMatches := reSnippet.FindAllStringSubmatch(html, limit*2)

	var results []searchResult
	for i := 0; i < len(linkMatches) && len(results) < limit; i++ {
		href := linkMatches[i][1]
		title := stripHTMLTags(linkMatches[i][2])

		// DuckDuckGo wraps URLs in a redirect; try to extract the actual URL
		if u, err := url.Parse(href); err == nil {
			if actual := u.Query().Get("uddg"); actual != "" {
				href = actual
			}
		}

		snippet := ""
		if i < len(snippetMatches) {
			snippet = stripHTMLTags(snippetMatches[i][1])
		}

		if title == "" {
			continue
		}

		results = append(results, searchResult{
			title:   strings.TrimSpace(title),
			url:     strings.TrimSpace(href),
			snippet: strings.TrimSpace(snippet),
		})
	}

	return results
}

// stripHTMLTags removes HTML tags from a string (simple version for search results).
func stripHTMLTags(s string) string {
	s = reTags.ReplaceAllString(s, "")
	s = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&nbsp;", " ").Replace(s)
	return strings.TrimSpace(s)
}
