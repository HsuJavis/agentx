package permission

import "strings"

// ToolPermissionContext implements a deny-list permission model.
// Default: allow. Tools are blocked by exact name or prefix match.
// All matching is case-insensitive.
type ToolPermissionContext struct {
	denyNames    map[string]bool // lowercased exact matches
	denyPrefixes []string        // lowercased prefixes
}

// New creates a ToolPermissionContext from deny name and prefix lists.
func New(denyNames []string, denyPrefixes []string) *ToolPermissionContext {
	names := make(map[string]bool, len(denyNames))
	for _, n := range denyNames {
		names[strings.ToLower(n)] = true
	}
	prefixes := make([]string, len(denyPrefixes))
	for i, p := range denyPrefixes {
		prefixes[i] = strings.ToLower(p)
	}
	return &ToolPermissionContext{
		denyNames:    names,
		denyPrefixes: prefixes,
	}
}

// Blocks returns true if the given tool name is denied by exact name or prefix match.
func (p *ToolPermissionContext) Blocks(toolName string) bool {
	lowered := strings.ToLower(toolName)
	if p.denyNames[lowered] {
		return true
	}
	for _, prefix := range p.denyPrefixes {
		if strings.HasPrefix(lowered, prefix) {
			return true
		}
	}
	return false
}

// AddDenyName adds an exact tool name to the deny list.
func (p *ToolPermissionContext) AddDenyName(name string) {
	p.denyNames[strings.ToLower(name)] = true
}

// AddDenyPrefix adds a prefix to the deny list.
func (p *ToolPermissionContext) AddDenyPrefix(prefix string) {
	p.denyPrefixes = append(p.denyPrefixes, strings.ToLower(prefix))
}
