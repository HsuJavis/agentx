package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/javis/agentx/internal/tool"
)

type readInput struct {
	FilePath string `json:"file_path"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// ReadTool reads file contents with optional offset and limit.
type ReadTool struct{}

func (r *ReadTool) Name() string        { return "Read" }
func (r *ReadTool) Description() string { return "Reads a file and returns its contents with line numbers." }

func (r *ReadTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string"},"offset":{"type":"integer"},"limit":{"type":"integer"}},"required":["file_path"]}`)
}

func (r *ReadTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in readInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid read input: %w", err)
	}
	if in.FilePath == "" {
		return &tool.ToolResult{Content: "file_path is required", IsError: true}, nil
	}

	data, err := os.ReadFile(in.FilePath)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error reading file: %s", err), IsError: true}, nil
	}

	lines := strings.Split(string(data), "\n")
	start := in.Offset
	if start < 0 {
		start = 0
	}
	if start > len(lines) {
		start = len(lines)
	}

	end := len(lines)
	if in.Limit > 0 {
		end = start + in.Limit
		if end > len(lines) {
			end = len(lines)
		}
	}

	selected := lines[start:end]
	var buf strings.Builder
	for i, line := range selected {
		lineNum := start + i + 1 // 1-based line numbers
		fmt.Fprintf(&buf, "%d\t%s\n", lineNum, line)
	}

	return &tool.ToolResult{Content: buf.String()}, nil
}
