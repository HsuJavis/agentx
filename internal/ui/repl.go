package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// REPLConfig configures the interactive REPL.
type REPLConfig struct {
	Prompt  string
	OnInput func(input string) error
	Theme   ColorTheme
}

// REPL implements an interactive read-eval-print loop.
type REPL struct {
	cfg REPLConfig
}

// NewREPL creates a new REPL with the given configuration.
func NewREPL(cfg REPLConfig) *REPL {
	if cfg.Prompt == "" {
		cfg.Prompt = "agentx> "
	}
	return &REPL{cfg: cfg}
}

// Run starts the REPL loop. It returns nil on clean exit (Ctrl+D / EOF).
func (r *REPL) Run() error {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Fprint(os.Stdout, r.cfg.Prompt)
		if !scanner.Scan() {
			// EOF (Ctrl+D) — clean exit
			fmt.Println()
			return nil
		}

		line := scanner.Text()

		// Support backslash continuation for multi-line input
		for strings.HasSuffix(line, "\\") {
			line = line[:len(line)-1] + "\n"
			fmt.Fprint(os.Stdout, "... ")
			if !scanner.Scan() {
				break
			}
			line += scanner.Text()
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Slash command detection
		if strings.HasPrefix(trimmed, "/") {
			if handled := r.handleSlashCommand(trimmed); handled {
				continue
			}
		}

		if r.cfg.OnInput != nil {
			if err := r.cfg.OnInput(trimmed); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
		}
	}
}

// handleSlashCommand processes built-in slash commands.
// Returns true if the command was handled internally.
func (r *REPL) handleSlashCommand(input string) bool {
	parts := strings.Fields(input)
	cmd := parts[0]

	switch cmd {
	case "/exit", "/quit":
		fmt.Println("Goodbye!")
		os.Exit(0)
		return true
	case "/help":
		r.printHelp(os.Stdout)
		return true
	case "/clear":
		// ANSI clear screen
		fmt.Print("\033[2J\033[H")
		return true
	case "/status":
		fmt.Println("(status not yet implemented)")
		return true
	case "/compact":
		fmt.Println("(compaction not yet implemented)")
		return true
	}

	// Unknown slash command — pass through to the handler
	return false
}

func (r *REPL) printHelp(w io.Writer) {
	help := `Available commands:
  /help     Show this help message
  /exit     Exit the REPL
  /quit     Exit the REPL
  /clear    Clear the screen
  /status   Show session status
  /compact  Compact conversation history

Multi-line input: end a line with \ to continue on the next line.
Press Ctrl+D to exit.`
	fmt.Fprintln(w, help)
}
