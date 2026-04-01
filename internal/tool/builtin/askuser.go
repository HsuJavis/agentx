package builtin

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/javis/agentx/internal/tool"
)

type askUserInput struct {
	Question string `json:"question"`
}

// AskUserTool asks the user a question and waits for their response via stdin.
type AskUserTool struct{}

func (a *AskUserTool) Name() string { return "AskUser" }
func (a *AskUserTool) Description() string {
	return "Ask the user a question and wait for their response. Use this when you need clarification or confirmation before proceeding."
}

func (a *AskUserTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"question":{"type":"string"}},"required":["question"]}`)
}

func (a *AskUserTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in askUserInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid askuser input: %w", err)
	}
	if in.Question == "" {
		return &tool.ToolResult{Content: "question is required", IsError: true}, nil
	}

	// Check if stdin is interactive (terminal)
	stat, err := os.Stdin.Stat()
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error checking stdin: %s", err), IsError: true}, nil
	}
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		return &tool.ToolResult{Content: "AskUser requires an interactive terminal (stdin is a pipe)", IsError: true}, nil
	}

	// Print question to stderr so it does not interfere with stdout pipes
	fmt.Fprintf(os.Stderr, "\n[AskUser] %s\n> ", in.Question)

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return &tool.ToolResult{Content: fmt.Sprintf("error reading input: %s", err), IsError: true}, nil
		}
		return &tool.ToolResult{Content: "no input received (EOF)", IsError: true}, nil
	}

	answer := scanner.Text()
	return &tool.ToolResult{Content: answer}, nil
}
