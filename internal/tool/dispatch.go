package tool

import (
	"context"
	"encoding/json"
	"fmt"
)

// Dispatcher routes tool calls to the appropriate tool in a registry.
type Dispatcher struct {
	registry *ToolRegistry
}

// NewDispatcher creates a Dispatcher backed by the given registry.
func NewDispatcher(registry *ToolRegistry) *Dispatcher {
	return &Dispatcher{registry: registry}
}

// Dispatch finds a tool by name and executes it with the given input.
func (d *Dispatcher) Dispatch(ctx context.Context, name string, input json.RawMessage) (*ToolResult, error) {
	t, ok := d.registry.Get(name)
	if !ok {
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
	return t.Run(ctx, input)
}
