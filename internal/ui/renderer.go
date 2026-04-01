package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"
)

// MarkdownRenderer renders markdown content for terminal display.
type MarkdownRenderer struct {
	renderer *glamour.TermRenderer
}

// NewMarkdownRenderer creates a renderer with the appropriate theme.
// If light is true, uses a light background style; otherwise dark.
func NewMarkdownRenderer(light bool) *MarkdownRenderer {
	style := styles.DarkStyleConfig
	if light {
		style = styles.LightStyleConfig
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(style),
		glamour.WithWordWrap(100),
	)
	if err != nil {
		// Fallback: return a renderer that outputs plain text
		return &MarkdownRenderer{}
	}
	return &MarkdownRenderer{renderer: r}
}

// RenderMarkdown renders a complete markdown string for display.
func (m *MarkdownRenderer) RenderMarkdown(md string) string {
	if m.renderer == nil {
		return md
	}
	out, err := m.renderer.Render(md)
	if err != nil {
		return md
	}
	return out
}

// RenderDelta prints a streaming text delta directly to stdout.
// Used for incremental SSE output — no markdown processing, just raw text.
func (m *MarkdownRenderer) RenderDelta(delta string) {
	fmt.Fprint(os.Stdout, delta)
}
