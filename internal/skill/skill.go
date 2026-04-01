package skill

import "context"

// Skill defines the interface for extensible skills.
type Skill interface {
	// Name returns the unique skill identifier.
	Name() string
	// Description returns a human-readable description.
	Description() string
	// Trigger reports whether this skill should activate for the given input.
	Trigger(input string) bool
	// Execute runs the skill with the provided input and returns the result.
	Execute(ctx context.Context, input string) (string, error)
}
