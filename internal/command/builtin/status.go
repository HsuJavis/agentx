package builtin

import (
	"context"
	"fmt"
	"os"
	"runtime"
)

// StatusCommand displays session information.
type StatusCommand struct{}

func (s *StatusCommand) Name() string        { return "status" }
func (s *StatusCommand) Aliases() []string    { return nil }
func (s *StatusCommand) Description() string  { return "Display current session status and system info." }

func (s *StatusCommand) Execute(ctx context.Context, args []string) error {
	cwd, _ := os.Getwd()
	fmt.Printf("AgentX Status\n")
	fmt.Printf("  Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("  Go version: %s\n", runtime.Version())
	fmt.Printf("  Working directory: %s\n", cwd)
	return nil
}
