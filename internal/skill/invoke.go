package skill

import (
	"context"
	"fmt"
	"strings"
)

// IsSkillInvocation checks whether the input is a /skillname invocation.
// Returns the skill name, remaining arguments, and whether it matched.
func IsSkillInvocation(input string) (name string, args string, ok bool) {
	input = strings.TrimSpace(input)
	if !strings.HasPrefix(input, "/") {
		return "", "", false
	}
	input = input[1:] // strip leading slash
	if input == "" {
		return "", "", false
	}
	parts := strings.SplitN(input, " ", 2)
	name = parts[0]
	if len(parts) > 1 {
		args = parts[1]
	}
	return name, args, true
}

// InvokeByName looks up a skill by name in the registry and executes it.
func InvokeByName(ctx context.Context, registry *SkillRegistry, name string, args string) (string, error) {
	s, ok := registry.Get(name)
	if !ok {
		return "", fmt.Errorf("skill not found: %s", name)
	}
	return s.Execute(ctx, args)
}
