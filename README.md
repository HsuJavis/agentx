# AgentX

Go-based AI agent harness CLI. Single static binary, cross-platform (Windows / macOS / Linux).

- **User Guide** — [docs/user-guide.md](docs/user-guide.md) — Installation, authentication, daily usage
- **Developer Guide** — [docs/developer-guide.md](docs/developer-guide.md) — Architecture, building from source, contributing

## Quick Start

```bash
# Install (macOS)
brew tap javis/tap && brew install agentx

# Authenticate (choose one)
export ANTHROPIC_API_KEY="sk-ant-api03-..."   # API key
agentx login                                   # or subscription OAuth

# Use
agentx run "explain this error"
agentx chat
```

## License

MIT
