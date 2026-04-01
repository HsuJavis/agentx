package cli

import (
	"fmt"
	"os"

	"github.com/javis/agentx/internal/config"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	flagModel   string
	flagAPIKey  string
	flagConfig  string
	flagVerbose bool
	flagNoColor bool

	// Loaded configuration
	appConfig config.Config
)

var rootCmd = &cobra.Command{
	Use:   "agentx",
	Short: "AgentX — an AI-powered coding agent",
	Long:  "AgentX is an interactive AI coding agent that runs in your terminal.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfgPath := flagConfig
		if cfgPath == "" {
			cfgPath = config.ConfigFilePath()
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		// CLI flags override config values
		if flagModel != "" {
			cfg.Model = flagModel
		}
		if flagAPIKey != "" {
			cfg.APIKey = flagAPIKey
		} else if cfg.APIKey == "" {
			cfg.APIKey = os.Getenv("ANTHROPIC_API_KEY")
		}
		if flagNoColor {
			cfg.Theme = "none"
		}
		appConfig = cfg
		return nil
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&flagModel, "model", "", "model to use (overrides config)")
	pf.StringVar(&flagAPIKey, "api-key", "", "API key (overrides config and ANTHROPIC_API_KEY)")
	pf.StringVar(&flagConfig, "config", "", "path to config file")
	pf.BoolVarP(&flagVerbose, "verbose", "v", false, "enable verbose output")
	pf.BoolVar(&flagNoColor, "no-color", false, "disable color output")
}

// Execute runs the root command.
func Execute() error {
	// Fast path: handle bare --version before full cobra dispatch
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		printVersion()
		return nil
	}
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return err
	}
	return nil
}
