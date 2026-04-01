package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/javis/agentx/internal/bootstrap"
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

	app, err := bootstrap.Run(context.Background(), &appConfig)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}

	theme := ui.ThemeForConfig(appConfig.Theme)
	sr := ui.NewStreamRenderer(theme, appConfig.Theme == "light")

	events := app.Orchestrator.SubmitAsync(cmd.Context(), prompt)
	sr.RenderStream(events)

	return nil
}
