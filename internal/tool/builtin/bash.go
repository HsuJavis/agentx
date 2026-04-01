package builtin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/javis/agentx/internal/tool"
)

const defaultBashTimeout = 120 * time.Second

type bashInput struct {
	Command string `json:"command"`
	Timeout int    `json:"timeout,omitempty"` // milliseconds
}

// BashTool executes shell commands.
type BashTool struct {
	WorkDir string
}

func (b *BashTool) Name() string        { return "Bash" }
func (b *BashTool) Description() string { return "Executes a bash command and returns its output." }

func (b *BashTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"command":{"type":"string"},"timeout":{"type":"integer"}},"required":["command"]}`)
}

func (b *BashTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in bashInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid bash input: %w", err)
	}
	if in.Command == "" {
		return &tool.ToolResult{Content: "command is required", IsError: true}, nil
	}

	timeout := defaultBashTimeout
	if in.Timeout > 0 {
		timeout = time.Duration(in.Timeout) * time.Millisecond
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-lc", in.Command)
	if b.WorkDir != "" {
		cmd.Dir = b.WorkDir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += stderr.String()
	}

	if ctx.Err() == context.DeadlineExceeded {
		return &tool.ToolResult{
			Content: fmt.Sprintf("Command timed out after %v\n%s", timeout, output),
			IsError: true,
		}, nil
	}

	if err != nil {
		return &tool.ToolResult{Content: output, IsError: true}, nil
	}

	return &tool.ToolResult{Content: output}, nil
}
