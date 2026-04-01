package bootstrap

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// WorkspaceContext captures metadata about the workspace the agent is running in.
type WorkspaceContext struct {
	RootDir   string
	GitRepo   bool
	FileCount int
	Platform  string
	GoVersion string
}

// DiscoverWorkspace probes the current working directory for workspace metadata.
func DiscoverWorkspace() *WorkspaceContext {
	ctx := &WorkspaceContext{
		Platform: runtime.GOOS,
	}

	if dir, err := os.Getwd(); err == nil {
		ctx.RootDir = dir
	}

	// Check for git repository
	if _, err := os.Stat(".git"); err == nil {
		ctx.GitRepo = true
	}

	// Count top-level entries as a rough file count
	entries, err := os.ReadDir(".")
	if err == nil {
		ctx.FileCount = len(entries)
	}

	// Get Go version
	if out, err := exec.Command("go", "version").Output(); err == nil {
		ctx.GoVersion = strings.TrimSpace(string(out))
	}

	return ctx
}
