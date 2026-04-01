package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/javis/agentx/internal/api/anthropic"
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
}

// Run executes the full bootstrap sequence and returns a ready-to-use App.
func Run(ctx context.Context, cfg *config.Config) (*App, error) {
	// Phase: EnvGuard — resolve API key
	apiKey := cfg.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if apiKey == "" {
		return nil, errors.New("API key is required (set ANTHROPIC_API_KEY, --api-key, or config api_key)")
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
	})

	sess := session.New("default")

	// Phase: DeferredInit — plugin/skill loading (placeholder)

	// Phase: Build API client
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
	}, nil
}
