package orchestrator

import (
	"context"

	"github.com/javis/agentx/internal/api"
	"github.com/javis/agentx/internal/permission"
	"github.com/javis/agentx/internal/session"
	"github.com/javis/agentx/internal/tool"
	"github.com/javis/agentx/pkg/types"
)

// Orchestrator coordinates the multi-turn conversation loop between the LLM,
// tools, and the permission system.
type Orchestrator struct {
	apiClient    api.Client
	tools        *tool.ToolRegistry
	dispatcher   *tool.Dispatcher
	permissions  *permission.ToolPermissionContext
	audit        *permission.AuditTrail
	usage        *UsageTracker
	budget       *BudgetEnforcer
	session      *session.Session
	systemPrompt string
	model        string
	events       chan types.StreamEvent
}

// OrchestratorConfig holds the dependencies needed to construct an Orchestrator.
type OrchestratorConfig struct {
	APIClient    api.Client
	Tools        *tool.ToolRegistry
	Permissions  *permission.ToolPermissionContext
	Session      *session.Session
	SystemPrompt string
	Model        string
	Budget       *BudgetEnforcer
}

// New creates an Orchestrator from the given configuration.
func New(cfg OrchestratorConfig) *Orchestrator {
	return &Orchestrator{
		apiClient:    cfg.APIClient,
		tools:        cfg.Tools,
		dispatcher:   tool.NewDispatcher(cfg.Tools),
		permissions:  cfg.Permissions,
		audit:        permission.NewAuditTrail(),
		usage:        NewUsageTracker(),
		budget:       cfg.Budget,
		session:      cfg.Session,
		systemPrompt: cfg.SystemPrompt,
		model:        cfg.Model,
	}
}

// Events returns a read-only channel for consuming stream events from the
// most recent Submit call.
func (o *Orchestrator) Events() <-chan types.StreamEvent {
	return o.events
}

// Submit adds the user message to the session and runs the turn loop.
// A new events channel is created for each call so the orchestrator can
// be reused across multiple turns in chat mode.
func (o *Orchestrator) Submit(ctx context.Context, userMessage string) (*types.TurnResult, error) {
	o.events = make(chan types.StreamEvent, 64)
	o.session.Append(types.UserMessage(userMessage))

	result, err := o.RunTurnLoop(ctx)
	close(o.events)
	return result, err
}

// SubmitAsync starts the turn loop in a goroutine and returns the events
// channel immediately. The caller reads events from the channel, then
// collects the result when the channel closes.
func (o *Orchestrator) SubmitAsync(ctx context.Context, userMessage string) <-chan types.StreamEvent {
	o.events = make(chan types.StreamEvent, 64)
	o.session.Append(types.UserMessage(userMessage))

	go func() {
		defer close(o.events)
		o.RunTurnLoop(ctx) //nolint:errcheck
	}()

	return o.events
}

func (o *Orchestrator) emit(ctx context.Context, ev types.StreamEvent) {
	select {
	case o.events <- ev:
	case <-ctx.Done():
	}
}
