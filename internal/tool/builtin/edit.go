package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/javis/agentx/internal/tool"
)

type editInput struct {
	FilePath   string `json:"file_path"`
	OldString  string `json:"old_string"`
	NewString  string `json:"new_string"`
	ReplaceAll bool   `json:"replace_all,omitempty"`
}

// EditTool performs string replacement in files.
type EditTool struct{}

func (e *EditTool) Name() string        { return "Edit" }
func (e *EditTool) Description() string { return "Performs exact string replacement in a file." }

func (e *EditTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string"},"old_string":{"type":"string"},"new_string":{"type":"string"},"replace_all":{"type":"boolean"}},"required":["file_path","old_string","new_string"]}`)
}

func (e *EditTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in editInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid edit input: %w", err)
	}
	if in.FilePath == "" {
		return &tool.ToolResult{Content: "file_path is required", IsError: true}, nil
	}
	if in.OldString == in.NewString {
		return &tool.ToolResult{Content: "old_string and new_string must differ", IsError: true}, nil
	}

	data, err := os.ReadFile(in.FilePath)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error reading file: %s", err), IsError: true}, nil
	}

	content := string(data)
	if !strings.Contains(content, in.OldString) {
		return &tool.ToolResult{Content: "old_string not found in file", IsError: true}, nil
	}

	if !in.ReplaceAll {
		count := strings.Count(content, in.OldString)
		if count > 1 {
			return &tool.ToolResult{
				Content: fmt.Sprintf("old_string appears %d times; use replace_all or provide more context to make it unique", count),
				IsError: true,
			}, nil
		}
	}

	var updated string
	if in.ReplaceAll {
		updated = strings.ReplaceAll(content, in.OldString, in.NewString)
	} else {
		updated = strings.Replace(content, in.OldString, in.NewString, 1)
	}

	if err := os.WriteFile(in.FilePath, []byte(updated), 0644); err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error writing file: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: fmt.Sprintf("Successfully edited %s", in.FilePath)}, nil
}
