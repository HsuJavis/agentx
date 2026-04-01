package command

import (
	"sort"
	"strings"
)

// CommandRegistry holds registered commands with case-insensitive lookup.
type CommandRegistry struct {
	commands map[string]Command // keyed by lowercase name
	aliases  map[string]string  // alias -> canonical lowercase name
}

// NewCommandRegistry creates an empty CommandRegistry.
func NewCommandRegistry() *CommandRegistry {
	return &CommandRegistry{
		commands: make(map[string]Command),
		aliases:  make(map[string]string),
	}
}

// Register adds a command to the registry.
func (r *CommandRegistry) Register(cmd Command) {
	key := strings.ToLower(cmd.Name())
	r.commands[key] = cmd
	for _, alias := range cmd.Aliases() {
		r.aliases[strings.ToLower(alias)] = key
	}
}

// Get finds a command by name or alias (case-insensitive).
func (r *CommandRegistry) Get(name string) (Command, bool) {
	key := strings.ToLower(name)
	if cmd, ok := r.commands[key]; ok {
		return cmd, true
	}
	if canonical, ok := r.aliases[key]; ok {
		cmd := r.commands[canonical]
		return cmd, true
	}
	return nil, false
}

// All returns all registered commands in sorted order.
func (r *CommandRegistry) All() []Command {
	keys := make([]string, 0, len(r.commands))
	for k := range r.commands {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	result := make([]Command, 0, len(keys))
	for _, k := range keys {
		result = append(result, r.commands[k])
	}
	return result
}
