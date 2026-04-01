package tool

// PoolConfig controls which tools are included in the assembled pool.
type PoolConfig struct {
	SimpleMode       bool
	PermissionFilter func(string) bool // returns true if tool is allowed
}

// simpleTools are the tools available in simple mode.
var simpleTools = map[string]bool{
	"bash":  true,
	"read":  true,
	"write": true,
	"edit":  true,
}

// AssemblePool filters a registry according to the given config.
func AssemblePool(registry *ToolRegistry, cfg PoolConfig) *ToolRegistry {
	var filtered []Tool
	for _, t := range registry.All() {
		if cfg.SimpleMode && !simpleTools[t.Name()] {
			continue
		}
		if cfg.PermissionFilter != nil && !cfg.PermissionFilter(t.Name()) {
			continue
		}
		filtered = append(filtered, t)
	}
	return NewRegistry(filtered)
}
