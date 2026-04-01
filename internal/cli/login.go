package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/javis/agentx/internal/auth"
	"github.com/spf13/cobra"
)

func init() {
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Log in with your Anthropic account",
		Long: `Authenticate with AgentX using an API key or subscription token.

You can provide:
  - An API key (sk-ant-api03-...)   for pay-per-use billing
  - An OAuth token (sk-ant-oat01-...) for subscription access (Claude Pro/Team/Enterprise)

The token is stored locally at ~/.config/agentx/oauth_token.json
To remove it, run 'agentx logout'.`,
		RunE: runLogin,
	}

	logoutCmd := &cobra.Command{
		Use:   "logout",
		Short: "Log out and remove stored credentials",
		RunE:  runLogout,
	}

	statusCmd := &cobra.Command{
		Use:   "auth-status",
		Short: "Show current authentication method and status",
		RunE:  runAuthStatus,
	}

	rootCmd.AddCommand(loginCmd, logoutCmd, statusCmd)
}

func runLogin(cmd *cobra.Command, args []string) error {
	fmt.Println("AgentX Login")
	fmt.Println()
	fmt.Println("Enter your Anthropic API key or OAuth token:")
	fmt.Println("  - API key:     sk-ant-api03-...")
	fmt.Println("  - OAuth token: sk-ant-oat01-...")
	fmt.Println()
	fmt.Print("Token: ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("no input received")
	}
	token := strings.TrimSpace(scanner.Text())

	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	// Detect token type and store accordingly
	switch {
	case strings.HasPrefix(token, "sk-ant-oat"):
		// OAuth subscription token
		oauthToken := &auth.Token{
			AccessToken: token,
			TokenType:   "bearer",
			ExpiresAt:   time.Now().Add(365 * 24 * time.Hour), // long-lived
		}
		if err := auth.SaveToken(oauthToken); err != nil {
			return fmt.Errorf("saving token: %w", err)
		}
		fmt.Println()
		fmt.Println("Subscription token saved. AgentX will use your subscription.")

	case strings.HasPrefix(token, "sk-ant-api"):
		// API key — save as OAuth token for consistent storage
		oauthToken := &auth.Token{
			AccessToken: token,
			TokenType:   "api_key",
			ExpiresAt:   time.Now().Add(10 * 365 * 24 * time.Hour), // effectively never
		}
		if err := auth.SaveToken(oauthToken); err != nil {
			return fmt.Errorf("saving token: %w", err)
		}
		fmt.Println()
		fmt.Println("API key saved. AgentX will use this key for requests.")

	default:
		// Unknown format, save anyway
		oauthToken := &auth.Token{
			AccessToken: token,
			TokenType:   "bearer",
			ExpiresAt:   time.Now().Add(365 * 24 * time.Hour),
		}
		if err := auth.SaveToken(oauthToken); err != nil {
			return fmt.Errorf("saving token: %w", err)
		}
		fmt.Println()
		fmt.Println("Token saved.")
	}

	fmt.Println("Run 'agentx auth-status' to verify.")
	return nil
}

func runLogout(cmd *cobra.Command, args []string) error {
	if err := auth.ClearToken(); err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	fmt.Println("Logged out. Stored credentials have been removed.")
	fmt.Println("AgentX will fall back to ANTHROPIC_API_KEY if set.")
	return nil
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	creds, err := auth.Resolve(&appConfig, flagAPIKey)
	if err != nil {
		fmt.Println("Authentication: not configured")
		fmt.Println()
		fmt.Println("Set up authentication with one of:")
		fmt.Println("  agentx login                    # interactive login")
		fmt.Println("  export ANTHROPIC_API_KEY=sk-...  # API key env var")
		fmt.Println("  agentx --api-key sk-... run ...  # API key via flag")
		return nil
	}

	switch creds.Method {
	case auth.MethodOAuth:
		fmt.Println("Authentication: OAuth subscription")
		if creds.OAuthToken != nil {
			if creds.OAuthToken.Expired() {
				fmt.Println("Token status:   expired (run 'agentx login' to refresh)")
			} else {
				remaining := time.Until(creds.OAuthToken.ExpiresAt).Round(time.Minute)
				fmt.Printf("Token status:   valid (expires in %v)\n", remaining)
			}
		} else {
			fmt.Println("Token source:   ANTHROPIC_AUTH_TOKEN env var")
		}
	case auth.MethodAPIKey:
		masked := creds.APIKey
		if len(masked) > 12 {
			masked = masked[:8] + "..." + masked[len(masked)-4:]
		}
		fmt.Printf("Authentication: API key (%s)\n", masked)
	}

	return nil
}
