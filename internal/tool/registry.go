package tool

import (
	"encoding/json"
	"sort"
	"strings"
)

// ToolRegistry is an immutable collection of tools, keyed by lowercase name.
type ToolRegistry struct {
	tools map[string]Tool
	order []string
}

// NewRegistry creates a ToolRegistry from a slice of tools.
func NewRegistry(tools []Tool) *ToolRegistry {
	m := make(map[string]Tool, len(tools))
	order := make([]string, 0, len(tools))
	for _, t := range tools {
		key := strings.ToLower(t.Name())
		if _, exists := m[key]; !exists {
			order = append(order, key)
		}
		m[key] = t
	}
	sort.Strings(order)
	return &ToolRegistry{tools: m, order: order}
}

// Get returns a tool by name (case-insensitive).
func (r *ToolRegistry) Get(name string) (Tool, bool) {
	t, ok := r.tools[strings.ToLower(name)]
	return t, ok
}

// All returns all registered tools in sorted order.
func (r *ToolRegistry) All() []Tool {
	result := make([]Tool, 0, len(r.order))
	for _, key := range r.order {
		result = append(result, r.tools[key])
	}
	return result
}

// Names returns sorted tool names.
func (r *ToolRegistry) Names() []string {
	names := make([]string, 0, len(r.order))
	for _, key := range r.order {
		names = append(names, r.tools[key].Name())
	}
	return names
}

// AsSchemas produces the tool schema list for API requests.
func (r *ToolRegistry) AsSchemas() []json.RawMessage {
	schemas := make([]json.RawMessage, 0, len(r.order))
	for _, key := range r.order {
		t := r.tools[key]
		schema := map[string]interface{}{
			"name":         t.Name(),
			"description":  t.Description(),
			"input_schema": json.RawMessage(t.InputSchema()),
		}
		data, err := json.Marshal(schema)
		if err != nil {
			continue
		}
		schemas = append(schemas, data)
	}
	return schemas
}
