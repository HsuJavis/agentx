# AgentX Developer Guide

## Table of Contents

- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Architecture Overview](#architecture-overview)
- [Package Reference](#package-reference)
- [Key Interfaces](#key-interfaces)
- [Adding a Built-in Tool](#adding-a-built-in-tool)
- [Adding a CLI Command](#adding-a-cli-command)
- [Adding an LLM Provider](#adding-an-llm-provider)
- [The Turn Loop](#the-turn-loop)
- [Bootstrap Sequence](#bootstrap-sequence)
- [Permission System](#permission-system)
- [Extensibility (Plugins / Skills / Memory)](#extensibility)
- [Testing](#testing)
- [Build & Release](#build--release)
- [Design Principles](#design-principles)

---

## Prerequisites

- Go 1.22+
- Git
- (Optional) [golangci-lint](https://golangci-lint.run/) for linting
- (Optional) [GoReleaser](https://goreleaser.com/) for cross-platform builds

---

## Getting Started

```bash
git clone https://github.com/javis/agentx.git
cd agentx

# Build
make build          # -> ./bin/agentx

# Run
make run            # build + run

# Test
make test           # go test -race ./...

# Lint
make lint           # golangci-lint run

# Clean
make clean          # remove bin/ and dist/
```

---

## Architecture Overview

```
cmd/agentx/main.go          Entry point (~15 lines, delegates to cli)
                                    |
                             internal/cli/
                            /       |       \
                    internal/ui   internal/bootstrap
                        |            |         \
                        |     internal/auth    internal/config
                        |            |
                        v            v
                  internal/orchestrator  <-- CORE: turn loop
                   /     |      \
            internal/   |    internal/
            api/        |    permission/
              |         |        |
              |         v        |
              |    internal/     |
              |    tool/         |
              |      |           |
              v      v           v
         internal/  internal/  internal/
         plugin/    skill/     memory/
              \       |        /
               v      v      v
              pkg/types/  (shared public types)
```

### Dependency Rules

- `pkg/types/` depends on nothing. All packages may import it.
- `internal/` packages never import `cmd/`.
- No circular dependencies.
- `internal/orchestrator/` is the core — it coordinates `api/`, `tool/`, `permission/`, and `session/`.

---

## Package Reference

### Core

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `pkg/types` | Shared types (Message, TurnResult, StreamEvent) | `message.go`, `turn.go`, `event.go` |
| `internal/config` | Config loading, cascade merge, migrations | `config.go`, `cascade.go`, `paths.go` |
| `internal/session` | Session CRUD, JSON persistence, compaction | `session.go`, `store.go`, `compaction.go` |
| `internal/auth` | API key + OAuth credential resolution | `auth.go`, `oauth.go` |

### Runtime

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `internal/orchestrator` | **Turn loop**, budget enforcement, usage tracking | `orchestrator.go`, `turnloop.go`, `budget.go` |
| `internal/bootstrap` | 7-phase startup sequence | `bootstrap.go`, `phases.go`, `trustgate.go` |

### API Layer

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `internal/api` | Client interface + shared types | `client.go` |
| `internal/api/anthropic` | Anthropic Messages API client | `client.go`, `stream.go` |
| `internal/api/openai` | OpenAI-compatible client | `client.go` |
| `internal/api/ollama` | Ollama local client | `client.go` |
| `internal/api/sse` | SSE state machine parser | `parser.go` |
| `internal/api/retry` | Error classification + backoff | `classifier.go`, `backoff.go` |

### Tool & Command

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `internal/tool` | Tool interface, registry, dispatcher | `tool.go`, `registry.go`, `dispatch.go` |
| `internal/tool/builtin` | 6 built-in tools | `bash.go`, `read.go`, `write.go`, `edit.go`, `glob.go`, `grep.go` |
| `internal/command` | Command interface, registry, router | `command.go`, `registry.go`, `router.go` |
| `internal/command/builtin` | Slash commands | `help.go`, `status.go`, `compact.go`, `config.go` |

### Safety

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `internal/permission` | Deny-list model, filtering, audit trail | `permission.go`, `filter.go`, `denial.go` |

### Extensibility

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `internal/plugin` | Plugin discovery + JSON manifest | `discovery.go`, `manifest.go`, `loader.go` |
| `internal/skill` | Skill registry + /name invocation | `skill.go`, `registry.go`, `invoke.go` |
| `internal/memory` | Filesystem-based persistent memory | `memdir.go`, `retrieval.go`, `types.go` |

### UI

| Package | Purpose | Key Files |
|---------|---------|-----------|
| `internal/cli` | Cobra CLI commands | `root.go`, `chat.go`, `run.go`, `login.go` |
| `internal/ui` | REPL, renderer, spinner, themes | `repl.go`, `renderer.go`, `spinner.go`, `theme.go`, `stream.go` |

---

## Key Interfaces

### `api.Client` — LLM provider abstraction

```go
// internal/api/client.go
type Client interface {
    Stream(ctx context.Context, req *MessageRequest) (<-chan StreamEvent, error)
    Send(ctx context.Context, req *MessageRequest) (*MessageResponse, error)
}
```

Implementations: `anthropic.Client`, `openai.Client`, `ollama.Client`

### `tool.Tool` — Tool abstraction

```go
// internal/tool/tool.go
type Tool interface {
    Name() string
    Description() string
    InputSchema() json.RawMessage
    Run(ctx context.Context, input json.RawMessage) (*ToolResult, error)
}
```

Implementations: `BashTool`, `ReadTool`, `WriteTool`, `EditTool`, `GlobTool`, `GrepTool`

### `command.Command` — Slash command abstraction

```go
// internal/command/command.go
type Command interface {
    Name() string
    Aliases() []string
    Description() string
    Execute(ctx context.Context, args []string) error
}
```

### `skill.Skill` — Skill abstraction

```go
// internal/skill/skill.go
type Skill interface {
    Name() string
    Description() string
    Trigger(input string) bool
    Execute(ctx context.Context, input string) (string, error)
}
```

---

## Adding a Built-in Tool

Create `internal/tool/builtin/mytool.go`:

```go
package builtin

import (
    "context"
    "encoding/json"

    "github.com/javis/agentx/internal/tool"
)

type myInput struct {
    Param string `json:"param"`
}

type MyTool struct{}

func (t *MyTool) Name() string        { return "MyTool" }
func (t *MyTool) Description() string { return "Does something useful." }

func (t *MyTool) InputSchema() json.RawMessage {
    return json.RawMessage(`{
        "type": "object",
        "properties": {
            "param": {"type": "string", "description": "The input parameter"}
        },
        "required": ["param"]
    }`)
}

func (t *MyTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
    var in myInput
    if err := json.Unmarshal(input, &in); err != nil {
        return &tool.ToolResult{Content: "invalid input: " + err.Error(), IsError: true}, nil
    }

    // Your logic here
    result := "processed: " + in.Param

    return &tool.ToolResult{Content: result}, nil
}
```

Register in `internal/bootstrap/bootstrap.go`:

```go
tools := tool.NewRegistry([]tool.Tool{
    // ... existing tools
    &builtin.MyTool{},
})
```

The tool appears in the API's `tools` array automatically. The LLM decides when to call it.

---

## Adding a CLI Command

Create `internal/cli/mycommand.go`:

```go
package cli

import "github.com/spf13/cobra"

func init() {
    cmd := &cobra.Command{
        Use:   "mycommand",
        Short: "Does something",
        RunE: func(cmd *cobra.Command, args []string) error {
            // appConfig is available (loaded in PersistentPreRunE)
            return nil
        },
    }
    rootCmd.AddCommand(cmd)
}
```

It auto-registers via `init()`. No other changes needed.

---

## Adding an LLM Provider

Create `internal/api/myprovider/client.go`:

```go
package myprovider

import (
    "context"
    "github.com/javis/agentx/internal/api"
)

type Client struct {
    // provider-specific fields
}

func NewClient(apiKey string) (*Client, error) {
    // ...
}

// Implement api.Client interface
func (c *Client) Stream(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error) {
    // Convert req to provider format, stream response,
    // emit api.StreamEvent on channel
}

func (c *Client) Send(ctx context.Context, req *api.MessageRequest) (*api.MessageResponse, error) {
    // Non-streaming variant
}
```

Wire it in `internal/bootstrap/bootstrap.go` based on config/model prefix.

---

## The Turn Loop

The heart of AgentX. Located in `internal/orchestrator/turnloop.go`.

```
User prompt
     |
     v
[Budget check] --> exceeded? --> return BudgetExceeded
     |
     v
[Filter tools by permissions]
     |
     v
[Build API request (messages + tool schemas)]
     |
     v
[Stream API call] --> emit events --> accumulate content blocks
     |
     v
[Stop reason?]
     |
     ├── end_turn / max_tokens --> return TurnResult (done)
     |
     └── tool_use --> for each tool_use block:
                        |
                        ├── [Permission check] --> denied? --> record denial, skip
                        |
                        └── [Dispatch tool] --> get result
                                |
                                v
                        [Append tool results as user message]
                                |
                                v
                        [Loop back to Budget check]  <-- multi-turn
```

### Key Design Decisions

- **Stream-first**: Events are emitted via channel as they arrive. UI renders in real-time.
- **Content block accumulation**: `input_json_delta` fragments are concatenated as strings, then parsed as JSON when the block completes.
- **Budget at boundary**: Token limits are checked once per turn at the loop entry, not per-tool.
- **New events channel per Submit()**: Allows the orchestrator to be reused across multiple chat turns.

---

## Bootstrap Sequence

Defined in `internal/bootstrap/bootstrap.go`. Runs 7 phases in order:

```
Phase 1: Auth         Resolve credentials (API key or OAuth)
Phase 2: AutoRefresh  Refresh expired OAuth tokens
Phase 3: Prefetch     Parallel workspace context discovery
Phase 4: TrustGate    Assert trust (gates plugin/skill loading)
Phase 5: Setup        Build tool registry, create session
Phase 6: DeferredInit Plugin/skill loading (placeholder)
Phase 7: Orchestrator Wire everything together
```

Fast paths: `--version` and `--help` skip bootstrap entirely (handled in `cli/root.go`).

---

## Permission System

Located in `internal/permission/`. Uses a **deny-list** model.

```go
// Default: all tools allowed
perms := permission.New(nil, nil)

// Block specific tools
perms := permission.New(
    []string{"Bash", "Write"},       // exact name deny
    []string{"dangerous_"},          // prefix deny
)

// Check
perms.Blocks("Bash")         // true
perms.Blocks("Read")         // false
perms.Blocks("dangerous_rm") // true (prefix match)
```

### Design Principles

1. **Filter at retrieval, not execution** — blocked tools are removed before the LLM sees them.
2. **Case-insensitive** — prevents bypass via casing tricks.
3. **Immutable audit trail** — `PermissionDenial` records cannot be modified after creation.

---

## Extensibility

### Plugins

Plugins are discovered from filesystem directories containing `plugin.json`:

```json
{
  "name": "my-plugin",
  "version": "1.0.0",
  "description": "My custom plugin",
  "tools": [{"name": "MyTool", "description": "..."}],
  "skills": [{"name": "my-skill", "description": "...", "trigger": "keyword"}]
}
```

Default scan paths: `~/.config/agentx/plugins/`, `.agentx/plugins/`

### Skills

Skills are composable capabilities invoked via `/name`:

```go
type Skill interface {
    Name() string
    Description() string
    Trigger(input string) bool
    Execute(ctx context.Context, input string) (string, error)
}
```

### Memory

Filesystem-based persistent memory at `~/.local/share/agentx/memory/`:

```go
memdir := memory.NewMemDir(dataDir)
memdir.Store(entry)                          // persist
memdir.Search("query", nil, 10)              // keyword search
memdir.Evict(24 * time.Hour)                 // age-based cleanup
memdir.FindRelevant("context", 5)            // semantic retrieval
```

---

## Testing

```bash
# All tests
make test

# Specific package
go test ./internal/api/sse/...
go test ./internal/api/retry/...

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Writing Tests

Use `internal/testutil/` for mocks:

```go
import "github.com/javis/agentx/internal/testutil"

// Mock API client
mock := &testutil.MockClient{
    StreamFunc: func(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error) {
        ch := make(chan api.StreamEvent, 1)
        ch <- api.StreamEvent{Type: "message_stop"}
        close(ch)
        return ch, nil
    },
}

// Mock tool
mockTool := &testutil.MockTool{
    NameVal: "TestTool",
    RunFunc: func(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
        return &tool.ToolResult{Content: "ok"}, nil
    },
}
```

---

## Build & Release

### Local Build

```bash
make build                   # build for current platform
go build -o bin/agentx ./cmd/agentx   # same thing manually
```

Version info is injected via ldflags:

```bash
go build -ldflags "-X main.version=1.0.0 -X main.commit=$(git rev-parse HEAD) -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o bin/agentx ./cmd/agentx
```

### Cross-Platform Snapshot

```bash
goreleaser release --snapshot --clean
# Output in dist/
```

### Full Release

```bash
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions runs `.github/workflows/release.yml` which calls GoReleaser.

### Release Targets

| OS | Arch | Format |
|----|------|--------|
| linux | amd64, arm64 | tar.gz, deb, rpm, apk |
| darwin | amd64, arm64 | tar.gz |
| windows | amd64, arm64 | zip |

Plus: Homebrew formula, Scoop manifest, SHA256 checksums.

### CI Pipeline

`.github/workflows/ci.yml` runs on every push and PR:

1. **Lint** — golangci-lint
2. **Test** — `go test -race` on ubuntu / macos / windows
3. **Build** — verify compilation succeeds

---

## Design Principles

These are from the [Claude Code harness pattern catalog](../.claude/skills/harness-engineering/references/pattern-catalog.md):

1. **Composition over inheritance** — No deep type hierarchies. `Orchestrator` composes `Client` + `ToolRegistry` + `Session` + `PermissionContext`.

2. **Interfaces for DI** — `api.Client`, `tool.Tool`, `command.Command` enable mock testing and pluggable backends.

3. **Immutable registries** — `ToolRegistry` is built once during bootstrap, then read-only.

4. **Boundary enforcement** — Permissions at retrieval time, budgets at query engine boundary. One enforcement point, not scattered checks.

5. **Progressive initialization** — Cheap ops first (CLI parse, config load), expensive ops later (API client, tool registry). Fast paths for `--version`/`--help`.

6. **Deny-list permissions** — New tools work by default. Only explicitly blocked tools are filtered.

7. **Streaming-first** — Events flow through channels from API to UI. No buffering the full response.

8. **Zero CGO** — `CGO_ENABLED=0` ensures truly static binaries. Same binary works across Linux distros.

---

## File Counts

```
pkg/types/           3 files    Shared types
internal/config/     4 files    Configuration
internal/session/    4 files    Session management
internal/auth/       2 files    Authentication
internal/api/        8 files    API clients + SSE + retry
internal/tool/      10 files    Tool system + 6 builtins
internal/command/    8 files    Command system + 4 builtins
internal/orchestrator/ 5 files  Turn loop + budget + events
internal/bootstrap/  5 files    Startup sequence
internal/permission/ 3 files    Safety
internal/plugin/     3 files    Plugin extensibility
internal/skill/      3 files    Skill extensibility
internal/memory/     3 files    Persistent memory
internal/cli/        6 files    CLI commands
internal/ui/         5 files    Terminal UI
internal/testutil/   2 files    Test mocks
───────────────────────────────
Total:              ~75 files   ~5,500 lines of Go
```
