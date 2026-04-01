package cli

import (
	"fmt"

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
	theme := ui.ThemeForConfig(appConfig.Theme)
	renderer := ui.NewMarkdownRenderer(appConfig.Theme == "light")

	fmt.Println("AgentX interactive mode — type /help for commands, Ctrl+D to exit.")
	fmt.Println()

	repl := ui.NewREPL(ui.REPLConfig{
		Prompt: "agentx> ",
		OnInput: func(input string) error {
			// TODO: wire to orchestrator once available
			spin := ui.NewSpinner()
			spin.Start("Thinking...")

			// Placeholder: echo back until orchestrator is integrated
			spin.Stop()
			rendered := renderer.RenderMarkdown(fmt.Sprintf("**Echo:** %s", input))
			fmt.Println(rendered)
			return nil
		},
		Theme: theme,
	})

	return repl.Run()
}
