# AgentX User Guide

## Table of Contents

- [Installation](#installation)
- [Authentication](#authentication)
- [Basic Usage](#basic-usage)
- [Interactive Chat](#interactive-chat)
- [Model Selection](#model-selection)
- [Session Management](#session-management)
- [Configuration](#configuration)
- [Shell Completion](#shell-completion)
- [CI / Headless Usage](#ci--headless-usage)
- [Troubleshooting](#troubleshooting)

---

## Installation

### macOS

**Homebrew (recommended):**

```bash
brew tap javis/tap
brew install agentx
```

**Manual download:**

```bash
# Apple Silicon (M1/M2/M3/M4)
curl -L https://github.com/javis/agentx/releases/latest/download/agentx_Darwin_arm64.tar.gz | tar xz
sudo mv agentx /usr/local/bin/

# Intel
curl -L https://github.com/javis/agentx/releases/latest/download/agentx_Darwin_amd64.tar.gz | tar xz
sudo mv agentx /usr/local/bin/
```

### Linux

**Download binary:**

```bash
# amd64
curl -L https://github.com/javis/agentx/releases/latest/download/agentx_Linux_amd64.tar.gz | tar xz
sudo mv agentx /usr/local/bin/

# arm64 (Raspberry Pi, AWS Graviton, etc.)
curl -L https://github.com/javis/agentx/releases/latest/download/agentx_Linux_arm64.tar.gz | tar xz
sudo mv agentx /usr/local/bin/
```

**Debian / Ubuntu:**

```bash
curl -LO https://github.com/javis/agentx/releases/latest/download/agentx_amd64.deb
sudo dpkg -i agentx_amd64.deb
```

**RHEL / Fedora / CentOS:**

```bash
curl -LO https://github.com/javis/agentx/releases/latest/download/agentx_amd64.rpm
sudo rpm -i agentx_amd64.rpm
```

**Alpine:**

```bash
curl -LO https://github.com/javis/agentx/releases/latest/download/agentx_amd64.apk
sudo apk add --allow-untrusted agentx_amd64.apk
```

### Windows

**Scoop (recommended):**

```powershell
scoop bucket add javis https://github.com/javis/scoop-bucket
scoop install agentx
```

**Manual download:**

1. Download `agentx_Windows_amd64.zip` from [Releases](https://github.com/javis/agentx/releases/latest)
2. Extract `agentx.exe`
3. Move to a folder in your `PATH`, or add the folder to `PATH`

**Verify installation:**

```bash
agentx version
```

---

## Authentication

AgentX supports two authentication methods.

### Method 1: API Key (Pay-per-use)

Purchase API credits at [console.anthropic.com](https://console.anthropic.com), then set your key:

**macOS / Linux:**

```bash
export ANTHROPIC_API_KEY="sk-ant-api03-your-key-here"
```

Persist in shell profile:

```bash
# bash
echo 'export ANTHROPIC_API_KEY="sk-ant-api03-..."' >> ~/.bashrc && source ~/.bashrc

# zsh
echo 'export ANTHROPIC_API_KEY="sk-ant-api03-..."' >> ~/.zshrc && source ~/.zshrc

# fish
set -Ux ANTHROPIC_API_KEY "sk-ant-api03-..."
```

**Windows PowerShell:**

```powershell
# Current session
$env:ANTHROPIC_API_KEY = "sk-ant-api03-your-key-here"

# Persist permanently
[System.Environment]::SetEnvironmentVariable("ANTHROPIC_API_KEY", "sk-ant-api03-...", "User")
```

**Windows CMD:**

```cmd
:: Current session
set ANTHROPIC_API_KEY=sk-ant-api03-your-key-here

:: Persist permanently
setx ANTHROPIC_API_KEY "sk-ant-api03-..."
```

### Method 2: Subscription (Claude Pro / Team / Enterprise)

Use your existing Claude subscription. No additional API credits needed.

**Login (opens browser):**

```bash
agentx login
```

A browser window opens for authorization. After approving, AgentX stores the token locally and handles refresh automatically.

**Headless / CI (no browser):**

```bash
# If you have an OAuth token
export ANTHROPIC_AUTH_TOKEN="sk-ant-oat01-your-token"
```

### Manage Authentication

```bash
# Check which auth method is active
agentx auth-status

# Switch back to API key (remove subscription login)
agentx logout
```

### Priority Order

When multiple credentials exist, AgentX uses this priority:

| Priority | Source |
|----------|--------|
| 1 (highest) | `--api-key` command flag |
| 2 | `api_key` in config file |
| 3 | `ANTHROPIC_API_KEY` env var |
| 4 | Stored OAuth token (`agentx login`) |
| 5 (lowest) | `ANTHROPIC_AUTH_TOKEN` env var |

---

## Basic Usage

### Single Prompt (Non-interactive)

```bash
# Ask a question
agentx run "explain what this project does"

# Give a task (agent will use tools automatically)
agentx run "find all TODO comments in the codebase"

# Read and analyze files
agentx run "read main.go and suggest improvements"

# Execute and report
agentx run "run the tests and explain any failures"
```

### What the Agent Can Do

AgentX has 6 built-in tools it uses autonomously based on your prompt:

| Tool | What it does |
|------|-------------|
| **Bash** | Run shell commands (with 120s timeout) |
| **Read** | Read file contents with line numbers |
| **Write** | Create or overwrite files |
| **Edit** | Find-and-replace text in files |
| **Glob** | Find files by name pattern (`*.go`, `src/**/*.ts`) |
| **Grep** | Search file contents with regex |

You don't invoke these directly. Just describe what you want, and the agent decides which tools to use.

---

## Interactive Chat

```bash
agentx chat
```

This starts a persistent conversation. The agent remembers context across messages.

### REPL Commands

| Input | Action |
|-------|--------|
| Any text | Send as prompt |
| `/help` | List available commands |
| `/status` | Show session info (messages, tokens) |
| `/compact` | Compress conversation history |
| `/clear` | Clear the terminal screen |
| `Ctrl+D` | Exit the REPL |
| `Ctrl+C` | Cancel the current request |

### Multiline Input

End a line with `\` to continue typing on the next line:

```
agentx> Write a function that\
takes two numbers and\
returns their sum
```

---

## Model Selection

```bash
# Default model (Claude Sonnet 4)
agentx run "hello"

# Fast & cheap (Haiku)
agentx run --model claude-haiku-4-5-20251001 "quick question"

# Most capable (Opus)
agentx run --model claude-opus-4-20250514 "complex architectural analysis"
```

Available models:

| Model | Best for |
|-------|----------|
| `claude-sonnet-4-20250514` | Balanced (default) |
| `claude-haiku-4-5-20251001` | Fast tasks, lower cost |
| `claude-opus-4-20250514` | Complex reasoning, large codebases |

---

## Session Management

```bash
# List all saved sessions
agentx resume

# Resume a specific session
agentx resume <session-id>
```

Sessions are saved automatically. Each session stores the full conversation history and token usage.

---

## Configuration

### Config File Locations

| Platform | Path |
|----------|------|
| macOS | `~/.config/agentx/config.json` |
| Linux | `~/.config/agentx/config.json` |
| Windows | `%APPDATA%\agentx\config.json` |

Override: `AGENTX_CONFIG_DIR` env var or `--config` flag.

### Project-level Config

Place `.agentx/config.json` in your project root. It overrides global config for that project.

### Example Config

```json
{
  "version": 1,
  "model": "claude-sonnet-4-20250514",
  "max_tokens": 16384,
  "max_turns": 10,
  "theme": "dark"
}
```

| Field | Default | Description |
|-------|---------|-------------|
| `model` | `claude-sonnet-4-20250514` | Default model |
| `max_tokens` | `16384` | Max output tokens per response |
| `max_turns` | `10` | Max tool-use turns per prompt |
| `theme` | `dark` | Color theme (`dark` / `light` / `none`) |
| `api_key` | (empty) | API key (prefer env var instead) |

### Data Storage

| Platform | Sessions | OAuth Token |
|----------|----------|-------------|
| macOS | `~/.local/share/agentx/sessions/` | `~/.config/agentx/oauth_token.json` |
| Linux | `~/.local/share/agentx/sessions/` | `~/.config/agentx/oauth_token.json` |
| Windows | `%LOCALAPPDATA%\agentx\sessions\` | `%APPDATA%\agentx\oauth_token.json` |

---

## Shell Completion

### Bash

```bash
# System-wide
agentx completion bash | sudo tee /etc/bash_completion.d/agentx > /dev/null

# Per-user
echo 'source <(agentx completion bash)' >> ~/.bashrc
```

### Zsh

```bash
agentx completion zsh > "${fpath[1]}/_agentx"
# or
echo 'source <(agentx completion zsh)' >> ~/.zshrc
```

### Fish

```bash
agentx completion fish > ~/.config/fish/completions/agentx.fish
```

### PowerShell

```powershell
agentx completion powershell | Out-String | Invoke-Expression
# To persist, add the above to your PowerShell profile
```

---

## CI / Headless Usage

AgentX works without a terminal (CI pipelines, Docker, SSH sessions).

### GitHub Actions

```yaml
- name: Run AgentX
  env:
    ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}
  run: agentx run "review the changes in this PR" --no-color
```

### Docker

```bash
docker run --rm \
  -e ANTHROPIC_API_KEY="$ANTHROPIC_API_KEY" \
  -v $(pwd):/workspace -w /workspace \
  agentx run "analyze this project" --no-color
```

### SSH / Headless

```bash
ANTHROPIC_AUTH_TOKEN="sk-ant-oat01-..." agentx run "task" --no-color
```

Use `--no-color` to disable ANSI codes for clean log output.

---

## Troubleshooting

### "API key is required" / "no authentication found"

Set up authentication:

```bash
agentx login                                  # subscription
# or
export ANTHROPIC_API_KEY="sk-ant-api03-..."   # API key
```

### "rate_limit_error"

You're sending too many requests. Solutions:
- Wait a few seconds and retry
- Use a smaller model: `--model claude-haiku-4-5-20251001`
- Reduce `max_turns` in config

### "OAuth token expired"

```bash
agentx login   # re-authenticate
```

AgentX auto-refreshes tokens when possible. If auto-refresh fails, re-login.

### No color / garbled output on Windows

- Use **Windows Terminal** (not legacy CMD)
- Or pass `--no-color` for plain text

### Command not found

Ensure the binary location is in `PATH`:

```bash
# Check where it is
which agentx         # macOS/Linux
where agentx         # Windows

# Common locations to add to PATH
# macOS/Linux: /usr/local/bin, ~/go/bin
# Windows: Add folder via System Settings > Environment Variables
```

### Verbose mode

```bash
agentx -v run "debug this"
```

Enables detailed logging of API calls and tool execution.
