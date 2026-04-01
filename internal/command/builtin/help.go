package builtin

import (
	"context"
	"fmt"
	"strings"

	"github.com/javis/agentx/internal/command"
)

// HelpCommand displays available commands.
type HelpCommand struct {
	Registry *command.CommandRegistry
}

func (h *HelpCommand) Name() string        { return "help" }
func (h *HelpCommand) Aliases() []string    { return []string{"h", "?"} }
func (h *HelpCommand) Description() string  { return "Display available commands and usage information." }

func (h *HelpCommand) Execute(ctx context.Context, args []string) error {
	var buf strings.Builder
	buf.WriteString("Available commands:\n\n")
	for _, cmd := range h.Registry.All() {
		aliases := cmd.Aliases()
		if len(aliases) > 0 {
			fmt.Fprintf(&buf, "  /%s (%s) — %s\n", cmd.Name(), strings.Join(aliases, ", "), cmd.Description())
		} else {
			fmt.Fprintf(&buf, "  /%s — %s\n", cmd.Name(), cmd.Description())
		}
	}
	fmt.Print(buf.String())
	return nil
}
