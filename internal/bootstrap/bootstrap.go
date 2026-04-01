package bootstrap

import (
	"context"
	"fmt"
	"os"

	"github.com/javis/agentx/internal/api/anthropic"
	"github.com/javis/agentx/internal/auth"
	"github.com/javis/agentx/internal/config"
	"github.com/javis/agentx/internal/orchestrator"
	"github.com/javis/agentx/internal/permission"
	"github.com/javis/agentx/internal/session"
	"github.com/javis/agentx/internal/tool"
	"github.com/javis/agentx/internal/tool/builtin"
)

// App holds all initialized components after a successful bootstrap.
type App struct {
	Config       *config.Config
	Session      *session.Session
	Orchestrator *orchestrator.Orchestrator
	Workspace    *WorkspaceContext
	TrustGate    *TrustGate
	Tools        *tool.ToolRegistry
	Auth         *auth.Credentials
}

// Run executes the full bootstrap sequence and returns a ready-to-use App.
func Run(ctx context.Context, cfg *config.Config) (*App, error) {
	// Phase: Auth — resolve credentials (API key or OAuth token)
	creds, err := auth.Resolve(cfg, cfg.APIKey)
	if err != nil {
		return nil, fmt.Errorf("authentication: %w", err)
	}

	// If using OAuth with expired token, try auto-refresh
	if creds.Method == auth.MethodOAuth && creds.OAuthToken != nil && creds.OAuthToken.Expired() {
		if creds.OAuthToken.RefreshToken != "" {
			oauthCfg := auth.DefaultOAuthConfig()
			newToken, err := auth.RefreshAccessToken(ctx, oauthCfg, creds.OAuthToken.RefreshToken)
			if err != nil {
				return nil, fmt.Errorf("token refresh failed (run `agentx login` again): %w", err)
			}
			if err := auth.SaveToken(newToken); err != nil {
				return nil, fmt.Errorf("saving refreshed token: %w", err)
			}
			creds.AccessToken = newToken.AccessToken
			creds.OAuthToken = newToken
		} else {
			return nil, fmt.Errorf("OAuth token expired and no refresh token available — run `agentx login`")
		}
	}

	// Phase: Prefetch
	prefetch := RunPrefetch(ctx)
	if prefetch.Err != nil {
		return nil, fmt.Errorf("bootstrap prefetch: %w", prefetch.Err)
	}

	// Phase: TrustGate
	gate := NewTrustGate()
	gate.AssertTrust()

	// Phase: Setup — build tool registry with all builtin tools
	workDir, _ := os.Getwd()
	tools := tool.NewRegistry([]tool.Tool{
		&builtin.BashTool{WorkDir: workDir},
		&builtin.ReadTool{},
		&builtin.WriteTool{},
		&builtin.EditTool{},
		&builtin.GlobTool{},
		&builtin.GrepTool{},
		&builtin.WebFetchTool{},
		&builtin.WebSearchTool{},
		&builtin.NotebookEditTool{},
		&builtin.AskUserTool{},
	})

	sess := session.New("default")

	// Phase: Build API client based on auth method
	// OAuth tokens are sent as x-api-key (Anthropic uses the same header for both).
	apiKey := creds.APIKey
	if apiKey == "" && creds.AccessToken != "" {
		apiKey = creds.AccessToken
	}

	client, err := anthropic.NewClient(apiKey)
	if err != nil {
		return nil, fmt.Errorf("bootstrap api client: %w", err)
	}

	// Phase: Build orchestrator
	model := cfg.Model
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}

	perms := permission.New(nil, nil)
	budget := orchestrator.NewBudgetEnforcer(0, 0, cfg.MaxTurns, 0)

	orch := orchestrator.New(orchestrator.OrchestratorConfig{
		APIClient:    client,
		Tools:        tools,
		Permissions:  perms,
		Session:      sess,
		SystemPrompt: "You are AgentX, an AI coding assistant. You have access to tools for reading, writing, editing files, running bash commands, and searching with glob/grep. Use tools when needed to help the user.",
		Model:        model,
		Budget:       budget,
	})

	return &App{
		Config:       cfg,
		Session:      sess,
		Orchestrator: orch,
		Workspace:    prefetch.Workspace,
		TrustGate:    gate,
		Tools:        tools,
		Auth:         creds,
	}, nil
}
