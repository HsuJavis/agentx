package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/javis/agentx/internal/tool"
)

type grepInput struct {
	Pattern    string `json:"pattern"`
	Path       string `json:"path,omitempty"`
	Glob       string `json:"glob,omitempty"`
	OutputMode string `json:"output_mode,omitempty"` // files_with_matches, content, count
}

// GrepTool searches file contents using regular expressions.
type GrepTool struct{}

func (g *GrepTool) Name() string        { return "Grep" }
func (g *GrepTool) Description() string { return "Searches file contents using regular expressions." }

func (g *GrepTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"pattern":{"type":"string"},"path":{"type":"string"},"glob":{"type":"string"},"output_mode":{"type":"string"}},"required":["pattern"]}`)
}

func (g *GrepTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in grepInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid grep input: %w", err)
	}
	if in.Pattern == "" {
		return &tool.ToolResult{Content: "pattern is required", IsError: true}, nil
	}

	re, err := regexp.Compile(in.Pattern)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("invalid regex: %s", err), IsError: true}, nil
	}

	mode := in.OutputMode
	if mode == "" {
		mode = "files_with_matches"
	}

	baseDir := in.Path
	if baseDir == "" {
		baseDir, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}

	var globPattern string
	if in.Glob != "" {
		globPattern = in.Glob
	}

	var matchedFiles []string
	var contentLines []string
	totalMatches := 0

	walkErr := filepath.WalkDir(baseDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			// Skip hidden directories
			if d.Name() != "." && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		if globPattern != "" {
			matched, _ := filepath.Match(globPattern, d.Name())
			if !matched {
				return nil
			}
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		content := string(data)
		lines := strings.Split(content, "\n")

		switch mode {
		case "count":
			count := len(re.FindAllStringIndex(content, -1))
			if count > 0 {
				matchedFiles = append(matchedFiles, path)
				totalMatches += count
			}

		case "content":
			var found bool
			for i, line := range lines {
				if re.MatchString(line) {
					found = true
					totalMatches++
					contentLines = append(contentLines, fmt.Sprintf("%s:%d:%s", path, i+1, line))
				}
			}
			if found {
				matchedFiles = append(matchedFiles, path)
			}

		default: // files_with_matches
			if re.MatchString(content) {
				matchedFiles = append(matchedFiles, path)
			}
		}
		return nil
	})

	if walkErr != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("search error: %s", walkErr), IsError: true}, nil
	}

	var result string
	switch mode {
	case "count":
		result = fmt.Sprintf("Total matches: %d across %d files\n", totalMatches, len(matchedFiles))
		for _, f := range matchedFiles {
			result += f + "\n"
		}
	case "content":
		if len(contentLines) == 0 {
			result = "No matches found."
		} else {
			result = strings.Join(contentLines, "\n")
		}
	default:
		if len(matchedFiles) == 0 {
			result = "No files matched."
		} else {
			result = strings.Join(matchedFiles, "\n")
		}
	}

	return &tool.ToolResult{Content: result}, nil
}
