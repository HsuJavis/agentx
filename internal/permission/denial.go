package permission

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/javis/agentx/pkg/types"
)

// NewDenial creates an immutable permission denial record.
func NewDenial(toolName, reason string) types.PermissionDenial {
	return types.PermissionDenial{
		ToolName:  toolName,
		Reason:    reason,
		Timestamp: time.Now(),
	}
}

// AuditTrail accumulates permission denials.
type AuditTrail struct {
	mu      sync.Mutex
	denials []types.PermissionDenial
}

// NewAuditTrail creates a new empty audit trail.
func NewAuditTrail() *AuditTrail {
	return &AuditTrail{}
}

// Record appends a denial to the audit trail.
func (a *AuditTrail) Record(denial types.PermissionDenial) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.denials = append(a.denials, denial)
}

// All returns a copy of all recorded denials.
func (a *AuditTrail) All() []types.PermissionDenial {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]types.PermissionDenial, len(a.denials))
	copy(out, a.denials)
	return out
}

// AsMarkdown returns a markdown-formatted report of all denials.
func (a *AuditTrail) AsMarkdown() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.denials) == 0 {
		return "No permission denials recorded."
	}
	var sb strings.Builder
	sb.WriteString("## Permission Denials\n\n")
	sb.WriteString("| # | Tool | Reason | Time |\n")
	sb.WriteString("|---|------|--------|------|\n")
	for i, d := range a.denials {
		sb.WriteString(fmt.Sprintf("| %d | %s | %s | %s |\n",
			i+1, d.ToolName, d.Reason, d.Timestamp.Format(time.RFC3339)))
	}
	return sb.String()
}
