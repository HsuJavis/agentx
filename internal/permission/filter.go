package permission

import "github.com/javis/agentx/internal/tool"

// FilterTools removes tools that are blocked by the permission context.
// This is called at retrieval time, not execution time.
func FilterTools(tools []tool.Tool, pctx *ToolPermissionContext) []tool.Tool {
	allowed := make([]tool.Tool, 0, len(tools))
	for _, t := range tools {
		if !pctx.Blocks(t.Name()) {
			allowed = append(allowed, t)
		}
	}
	return allowed
}
