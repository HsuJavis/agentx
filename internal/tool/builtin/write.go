package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/javis/agentx/internal/tool"
)

type writeInput struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

// WriteTool writes content to a file, creating parent directories as needed.
type WriteTool struct{}

func (w *WriteTool) Name() string        { return "Write" }
func (w *WriteTool) Description() string { return "Writes content to a file, creating directories as needed." }

func (w *WriteTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string"},"content":{"type":"string"}},"required":["file_path","content"]}`)
}

func (w *WriteTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in writeInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid write input: %w", err)
	}
	if in.FilePath == "" {
		return &tool.ToolResult{Content: "file_path is required", IsError: true}, nil
	}

	dir := filepath.Dir(in.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error creating directory: %s", err), IsError: true}, nil
	}

	if err := os.WriteFile(in.FilePath, []byte(in.Content), 0644); err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error writing file: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: fmt.Sprintf("Successfully wrote %d bytes to %s", len(in.Content), in.FilePath)}, nil
}
