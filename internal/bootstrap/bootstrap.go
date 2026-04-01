package bootstrap

import (
	"context"
	"errors"
	"fmt"

	"github.com/javis/agentx/internal/config"
	"github.com/javis/agentx/internal/orchestrator"
	"github.com/javis/agentx/internal/permission"
	"github.com/javis/agentx/internal/session"
	"github.com/javis/agentx/internal/tool"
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
// The stages correspond to the 7-phase bootstrap graph:
//  1. Config (provided by CLI)
//  2. EnvGuard — verify API key
//  3. Prefetch — parallel workspace + config discovery
//  4. TrustGate — assert trust
//  5. Setup — build tool registry, session
//  6. DeferredInit — plugin/skill loading (placeholder)
//  7. Build orchestrator and return App
func Run(ctx context.Context, cfg *config.Config) (*App, error) {
	// Phase: EnvGuard — ensure API key is present
	if cfg.APIKey == "" {
		return nil, errors.New("bootstrap: API key is required (set ANTHROPIC_API_KEY or config api_key)")
	}

	// Phase: Prefetch — parallel workspace discovery
	prefetch := RunPrefetch(ctx)
	if prefetch.Err != nil {
		return nil, fmt.Errorf("bootstrap prefetch: %w", prefetch.Err)
	}

	// Phase: TrustGate
	gate := NewTrustGate()
	gate.AssertTrust()

	// Phase: Setup — build tool registry and session
	// Register builtin tools (empty for now; tools are added by the CLI layer)
	registry := tool.NewRegistry(nil)
	sess := session.New("default")

	// Phase: DeferredInit — future plugin/skill loading
	// No-op for now; will be wired when the extensibility layer is ready.

	// Phase: Build orchestrator
	perms := permission.New(nil, nil)
	budget := orchestrator.NewBudgetEnforcer(0, 0, cfg.MaxTurns, 0)

	orch := orchestrator.New(orchestrator.OrchestratorConfig{
		APIClient:    nil, // Injected by the CLI layer before first Submit
		Tools:        registry,
		Permissions:  perms,
		Session:      sess,
		SystemPrompt: "",
		Budget:       budget,
	})

	return &App{
		Config:       cfg,
		Session:      sess,
		Orchestrator: orch,
		Workspace:    prefetch.Workspace,
		TrustGate:    gate,
		Tools:        registry,
	}, nil
}
