package cli

import (
	"fmt"
	"strings"

	"github.com/javis/agentx/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	runCmd := &cobra.Command{
		Use:   "run [prompt]",
		Short: "Execute a single prompt (non-interactive)",
		Args:  cobra.MinimumNArgs(1),
		RunE:  runOnce,
	}
	rootCmd.AddCommand(runCmd)
}

func runOnce(cmd *cobra.Command, args []string) error {
	prompt := strings.Join(args, " ")
	renderer := ui.NewMarkdownRenderer(appConfig.Theme == "light")

	spin := ui.NewSpinner()
	spin.Start("Thinking...")

	// TODO: wire to orchestrator once available
	// Placeholder response
	_ = prompt
	response := fmt.Sprintf("**Echo:** %s", prompt)

	spin.Stop()
	fmt.Println(renderer.RenderMarkdown(response))
	return nil
}
