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
// tools, and the permission system. It is the central runtime of the agent.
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
	events       chan types.StreamEvent
}

// OrchestratorConfig holds the dependencies needed to construct an Orchestrator.
type OrchestratorConfig struct {
	APIClient    api.Client
	Tools        *tool.ToolRegistry
	Permissions  *permission.ToolPermissionContext
	Session      *session.Session
	SystemPrompt string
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
		events:       make(chan types.StreamEvent, 64),
	}
}

// Events returns a read-only channel for consuming stream events.
// The channel is closed when a Submit call completes.
func (o *Orchestrator) Events() <-chan types.StreamEvent {
	return o.events
}

// Submit adds the user message to the session and runs the turn loop.
// Events are emitted on the Events() channel. The channel is closed when done.
func (o *Orchestrator) Submit(ctx context.Context, userMessage string) (*types.TurnResult, error) {
	o.session.Append(types.UserMessage(userMessage))

	result, err := o.RunTurnLoop(ctx)

	close(o.events)
	return result, err
}

// emit sends an event on the events channel without blocking if the context is done.
func (o *Orchestrator) emit(ctx context.Context, ev types.StreamEvent) {
	select {
	case o.events <- ev:
	case <-ctx.Done():
	}
}
