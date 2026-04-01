package cli

import (
	"context"
	"fmt"

	"github.com/javis/agentx/internal/bootstrap"
	"github.com/javis/agentx/internal/ui"
	"github.com/spf13/cobra"
)

func init() {
	chatCmd := &cobra.Command{
		Use:   "chat",
		Short: "Start an interactive REPL session",
		RunE:  runChat,
	}
	rootCmd.AddCommand(chatCmd)
}

func runChat(cmd *cobra.Command, args []string) error {
	app, err := bootstrap.Run(context.Background(), &appConfig)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}

	theme := ui.ThemeForConfig(appConfig.Theme)
	fmt.Println("AgentX interactive mode — type /help for commands, Ctrl+D to exit.")
	fmt.Println()

	repl := ui.NewREPL(ui.REPLConfig{
		Prompt: "agentx> ",
		OnInput: func(input string) error {
			sr := ui.NewStreamRenderer(theme, appConfig.Theme == "light")
			events := app.Orchestrator.SubmitAsync(cmd.Context(), input)
			sr.RenderStream(events)
			return nil
		},
		Theme: theme,
	})

	return repl.Run()
}
