package ui

import (
	"fmt"
	"os"

	"github.com/javis/agentx/pkg/types"
)

// StreamRenderer consumes stream events and renders them to the terminal.
// It coordinates a spinner for thinking state and a renderer for content.
type StreamRenderer struct {
	spinner  *Spinner
	renderer *MarkdownRenderer
	theme    ColorTheme
}

// NewStreamRenderer creates a stream renderer with the given theme.
func NewStreamRenderer(theme ColorTheme, light bool) *StreamRenderer {
	return &StreamRenderer{
		spinner:  NewSpinner(),
		renderer: NewMarkdownRenderer(light),
		theme:    theme,
	}
}

// RenderStream consumes stream events from the channel and renders them.
// It shows a spinner during thinking and streams text deltas as they arrive.
func (sr *StreamRenderer) RenderStream(events <-chan types.StreamEvent) {
	sawText := false
	toolSpinner := NewSpinner()

	sr.spinner.Start("Thinking...")

	for ev := range events {
		switch ev.Kind {
		case types.EventMessageDelta:
			if !sawText {
				sr.spinner.Stop()
				sawText = true
			}
			sr.renderer.RenderDelta(ev.Delta)

		case types.EventToolResult:
			if ev.IsError {
				toolSpinner.Fail(fmt.Sprintf("Tool `%s` failed", ev.ToolName))
			} else {
				if toolSpinner != nil {
					toolSpinner.Stop()
				}
			}
			// Render tool output as markdown
			md := fmt.Sprintf("\n### Tool `%s`\n\n```\n%s\n```\n", ev.ToolName, ev.Result)
			rendered := sr.renderer.RenderMarkdown(md)
			fmt.Fprint(os.Stdout, rendered)

			// Restart thinking spinner for next turn
			sr.spinner = NewSpinner()
			sr.spinner.Start("Thinking...")
			sawText = false
			toolSpinner = NewSpinner()

		case types.EventCommandMatch, types.EventToolMatch:
			toolSpinner.Start(fmt.Sprintf("Running `%s`...", ev.ToolName))

		case types.EventMessageStop:
			if !sawText {
				sr.spinner.Stop()
			}
			fmt.Fprintln(os.Stdout)
		}
	}
}
