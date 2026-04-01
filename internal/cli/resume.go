package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/javis/agentx/internal/config"
	"github.com/spf13/cobra"
)

func init() {
	resumeCmd := &cobra.Command{
		Use:   "resume [session-id]",
		Short: "Resume a previous session",
		Long:  "Without arguments, lists recent sessions. With a session ID, resumes that session.",
		RunE:  runResume,
	}
	rootCmd.AddCommand(resumeCmd)
}

func runResume(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return listSessions()
	}
	return resumeSession(args[0])
}

func listSessions() error {
	sessDir := config.SessionsDir()
	entries, err := os.ReadDir(sessDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No sessions found.")
			return nil
		}
		return fmt.Errorf("reading sessions directory: %w", err)
	}
	if len(entries) == 0 {
		fmt.Println("No sessions found.")
		return nil
	}
	fmt.Println("Recent sessions:")
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := filepath.Ext(name)
		if ext == ".json" {
			fmt.Printf("  %s\n", name[:len(name)-len(ext)])
		}
	}
	return nil
}

func resumeSession(sessionID string) error {
	// TODO: wire to session loader + orchestrator once available
	fmt.Printf("Resuming session: %s\n", sessionID)
	fmt.Println("(session resume not yet implemented — waiting for session/orchestrator packages)")
	return nil
}
