package command

import (
	"strings"

	"github.com/javis/agentx/internal/tool"
)

// ExecutionRegistry provides unified lookup across tools and commands.
type ExecutionRegistry struct {
	Tools    *tool.ToolRegistry
	Commands *CommandRegistry
}

// NewExecutionRegistry creates an ExecutionRegistry wrapping both registries.
func NewExecutionRegistry(tools *tool.ToolRegistry, commands *CommandRegistry) *ExecutionRegistry {
	return &ExecutionRegistry{Tools: tools, Commands: commands}
}

// LookupResult holds the result of a unified lookup.
type LookupResult struct {
	Kind    string // "tool" or "command"
	Tool    tool.Tool
	Command Command
}

// Lookup searches both registries for a name (case-insensitive).
func (e *ExecutionRegistry) Lookup(name string) (*LookupResult, bool) {
	// Commands take priority (they use / prefix convention)
	if cmd, ok := e.Commands.Get(name); ok {
		return &LookupResult{Kind: "command", Command: cmd}, true
	}
	if t, ok := e.Tools.Get(name); ok {
		return &LookupResult{Kind: "tool", Tool: t}, true
	}
	return nil, false
}

// IsCommand returns true if the input starts with a / prefix.
func IsCommand(input string) bool {
	trimmed := strings.TrimSpace(input)
	return strings.HasPrefix(trimmed, "/")
}
