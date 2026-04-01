package cli

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"github.com/javis/agentx/internal/auth"
	"github.com/spf13/cobra"
)

func init() {
	loginCmd := &cobra.Command{
		Use:   "login",
		Short: "Log in with your Anthropic subscription account",
		Long: `Authenticate using your Anthropic subscription (Claude Pro/Team/Enterprise).
This uses the OAuth device code flow — a browser window will open for you to authorize.

After login, agentx will use your subscription instead of an API key.
To switch back to API key mode, run 'agentx logout' and set ANTHROPIC_API_KEY.`,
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
	cfg := auth.DefaultOAuthConfig()
	ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Minute)
	defer cancel()

	fmt.Println("Initiating device authorization flow...")
	fmt.Println()

	dcr, err := auth.RequestDeviceCode(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to start login: %w", err)
	}

	fmt.Println("To authorize AgentX, open this URL in your browser:")
	fmt.Println()
	fmt.Printf("  %s\n", dcr.VerificationURI)
	fmt.Println()
	fmt.Printf("And enter this code: %s\n", dcr.UserCode)
	fmt.Println()

	// Try to open browser automatically
	if err := openBrowser(dcr.VerificationURI); err == nil {
		fmt.Println("(Browser opened automatically)")
		fmt.Println()
	}

	fmt.Println("Waiting for authorization...")

	token, err := auth.PollForToken(ctx, cfg, dcr.DeviceCode, dcr.Interval)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if err := auth.SaveToken(token); err != nil {
		return fmt.Errorf("saving credentials: %w", err)
	}

	fmt.Println()
	fmt.Println("Login successful! AgentX will now use your subscription.")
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
		fmt.Println("  agentx login                    # OAuth subscription login")
		fmt.Println("  export ANTHROPIC_API_KEY=sk-...  # API key")
		fmt.Println("  agentx --api-key sk-... run ...  # API key via flag")
		return nil
	}

	switch creds.Method {
	case auth.MethodOAuth:
		fmt.Println("Authentication: OAuth subscription")
		if creds.OAuthToken != nil {
			if creds.OAuthToken.Expired() {
				fmt.Println("Token status:   expired (will auto-refresh on next request)")
			} else {
				remaining := time.Until(creds.OAuthToken.ExpiresAt).Round(time.Minute)
				fmt.Printf("Token status:   valid (expires in %v)\n", remaining)
			}
			if creds.OAuthToken.Scope != "" {
				fmt.Printf("Scopes:         %s\n", creds.OAuthToken.Scope)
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

func openBrowser(url string) error {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	default:
		return fmt.Errorf("unsupported platform")
	}
	return exec.Command(cmd, args...).Start()
}
