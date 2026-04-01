package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/javis/agentx/internal/tool"
)

type globInput struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path,omitempty"`
}

// GlobTool searches for files matching a glob pattern.
type GlobTool struct{}

func (g *GlobTool) Name() string        { return "Glob" }
func (g *GlobTool) Description() string { return "Searches for files matching a glob pattern." }

func (g *GlobTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"pattern":{"type":"string"},"path":{"type":"string"}},"required":["pattern"]}`)
}

func (g *GlobTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in globInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid glob input: %w", err)
	}
	if in.Pattern == "" {
		return &tool.ToolResult{Content: "pattern is required", IsError: true}, nil
	}

	baseDir := in.Path
	if baseDir == "" {
		var err error
		baseDir, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}

	// If pattern contains **, use WalkDir; otherwise use filepath.Glob
	if strings.Contains(in.Pattern, "**") {
		return g.walkGlob(ctx, baseDir, in.Pattern)
	}

	fullPattern := in.Pattern
	if !filepath.IsAbs(fullPattern) {
		fullPattern = filepath.Join(baseDir, fullPattern)
	}
	matches, err := filepath.Glob(fullPattern)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("invalid pattern: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: formatGlobResult(matches)}, nil
}

func (g *GlobTool) walkGlob(ctx context.Context, baseDir, pattern string) (*tool.ToolResult, error) {
	// Convert ** pattern to work with WalkDir
	// Split pattern into directory prefix and file pattern parts
	var matches []string

	err := filepath.WalkDir(baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(baseDir, path)
		if err != nil {
			return nil
		}

		if matchDoubleGlob(pattern, relPath) {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("walk error: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: formatGlobResult(matches)}, nil
}

// matchDoubleGlob handles ** patterns by splitting on ** and matching segments.
func matchDoubleGlob(pattern, path string) bool {
	parts := strings.Split(pattern, "**")
	if len(parts) == 1 {
		matched, _ := filepath.Match(pattern, path)
		return matched
	}

	// For patterns like "**/*.go", check if suffix matches
	if parts[0] == "" && len(parts) == 2 {
		suffix := strings.TrimPrefix(parts[1], "/")
		if suffix == "" {
			return true
		}
		// Match against the filename or any path suffix
		matched, _ := filepath.Match(suffix, filepath.Base(path))
		return matched
	}

	// For patterns like "src/**/test.go"
	prefix := strings.TrimSuffix(parts[0], "/")
	suffix := strings.TrimPrefix(parts[len(parts)-1], "/")

	if prefix != "" && !strings.HasPrefix(path, prefix) {
		return false
	}
	if suffix != "" {
		matched, _ := filepath.Match(suffix, filepath.Base(path))
		return matched
	}
	return true
}

func formatGlobResult(matches []string) string {
	if len(matches) == 0 {
		return "No files found."
	}
	var buf strings.Builder
	for _, m := range matches {
		buf.WriteString(m)
		buf.WriteByte('\n')
	}
	return buf.String()
}
