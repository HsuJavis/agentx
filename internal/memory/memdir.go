package memory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// MemDir provides file-system-backed memory storage.
// Entries are stored as individual JSON files organized by type subdirectory.
type MemDir struct {
	root string
}

// NewMemDir creates a MemDir rooted at the given directory.
func NewMemDir(rootDir string) *MemDir {
	return &MemDir{root: rootDir}
}

// Store persists a memory entry as a JSON file under <root>/<type>/<id>.json.
func (m *MemDir) Store(entry MemoryEntry) error {
	dir := filepath.Join(m.root, string(entry.Type))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, entry.ID+".json"), data, 0o644)
}

// Load reads a memory entry by ID, scanning all type subdirectories.
func (m *MemDir) Load(id string) (*MemoryEntry, error) {
	types := []MemoryType{MemorySession, MemoryTeam, MemoryKnowledge, MemoryInteraction}
	for _, t := range types {
		path := filepath.Join(m.root, string(t), id+".json")
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		var entry MemoryEntry
		if err := json.Unmarshal(data, &entry); err != nil {
			return nil, err
		}
		return &entry, nil
	}
	return nil, os.ErrNotExist
}

// Delete removes a memory entry by ID from all type subdirectories.
func (m *MemDir) Delete(id string) error {
	types := []MemoryType{MemorySession, MemoryTeam, MemoryKnowledge, MemoryInteraction}
	for _, t := range types {
		path := filepath.Join(m.root, string(t), id+".json")
		err := os.Remove(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil {
			return nil
		}
	}
	return nil
}

// ListByType returns all entries of the given memory type.
func (m *MemDir) ListByType(memType MemoryType) ([]MemoryEntry, error) {
	dir := filepath.Join(m.root, string(memType))
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var result []MemoryEntry
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var me MemoryEntry
		if err := json.Unmarshal(data, &me); err != nil {
			continue
		}
		result = append(result, me)
	}
	return result, nil
}
