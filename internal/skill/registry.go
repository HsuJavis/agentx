package skill

import (
	"strings"
	"sync"
)

// SkillRegistry holds registered skills and supports lookup and matching.
type SkillRegistry struct {
	mu     sync.RWMutex
	skills map[string]Skill // keyed by lowercase name
	order  []Skill          // insertion order for All()
}

// NewRegistry creates an empty SkillRegistry.
func NewRegistry() *SkillRegistry {
	return &SkillRegistry{
		skills: make(map[string]Skill),
	}
}

// Register adds a skill to the registry.
func (r *SkillRegistry) Register(s Skill) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := strings.ToLower(s.Name())
	if _, exists := r.skills[key]; !exists {
		r.order = append(r.order, s)
	}
	r.skills[key] = s
}

// Get returns a skill by name (case-insensitive).
func (r *SkillRegistry) Get(name string) (Skill, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.skills[strings.ToLower(name)]
	return s, ok
}

// Match finds the first skill whose Trigger returns true for the input.
func (r *SkillRegistry) Match(input string) (Skill, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, s := range r.order {
		if s.Trigger(input) {
			return s, true
		}
	}
	return nil, false
}

// All returns all registered skills in insertion order.
func (r *SkillRegistry) All() []Skill {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Skill, len(r.order))
	copy(out, r.order)
	return out
}
