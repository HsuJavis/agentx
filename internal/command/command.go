package command

import "context"

// Command defines the interface for slash commands.
type Command interface {
	Name() string
	Aliases() []string
	Description() string
	Execute(ctx context.Context, args []string) error
}
