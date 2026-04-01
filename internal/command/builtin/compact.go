package builtin

import (
	"context"
	"fmt"
)

// CompactCommand triggers session compaction.
type CompactCommand struct {
	// OnCompact is called when compaction is triggered.
	// If nil, a no-op message is printed.
	OnCompact func(ctx context.Context) error
}

func (c *CompactCommand) Name() string        { return "compact" }
func (c *CompactCommand) Aliases() []string    { return nil }
func (c *CompactCommand) Description() string  { return "Compact the current session to reduce context size." }

func (c *CompactCommand) Execute(ctx context.Context, args []string) error {
	if c.OnCompact != nil {
		return c.OnCompact(ctx)
	}
	fmt.Println("Session compaction triggered.")
	return nil
}
