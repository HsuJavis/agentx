package memory

import "time"

// MemoryType classifies memory entries.
type MemoryType string

const (
	MemorySession     MemoryType = "session"
	MemoryTeam        MemoryType = "team"
	MemoryKnowledge   MemoryType = "knowledge"
	MemoryInteraction MemoryType = "interaction"
)

// MemoryEntry represents a single persisted memory record.
type MemoryEntry struct {
	ID        string     `json:"id"`
	Type      MemoryType `json:"type"`
	Content   string     `json:"content"`
	Tags      []string   `json:"tags,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
