package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/javis/agentx/internal/tool"
)

type notebookInput struct {
	FilePath  string `json:"file_path"`
	Action    string `json:"action"`               // "read", "add_cell", "edit_cell", "delete_cell"
	CellIndex int    `json:"cell_index,omitempty"`
	CellType  string `json:"cell_type,omitempty"`   // "code", "markdown"
	Source    string `json:"source,omitempty"`
}

// Notebook represents a Jupyter Notebook document.
type Notebook struct {
	Metadata      map[string]any `json:"metadata"`
	NBFormat      int            `json:"nbformat"`
	NBFormatMinor int            `json:"nbformat_minor"`
	Cells         []Cell         `json:"cells"`
}

// Cell represents a single cell in a notebook.
type Cell struct {
	CellType string         `json:"cell_type"`
	Source   []string       `json:"source"`
	Metadata map[string]any `json:"metadata"`
	Outputs  []any          `json:"outputs,omitempty"`
}

// NotebookEditTool reads, creates, and edits Jupyter Notebook files.
type NotebookEditTool struct{}

func (n *NotebookEditTool) Name() string { return "NotebookEdit" }
func (n *NotebookEditTool) Description() string {
	return "Read, create, and edit Jupyter Notebook (.ipynb) files. Supports reading all cells, adding new cells, editing existing cells, and deleting cells."
}

func (n *NotebookEditTool) InputSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"file_path":{"type":"string"},"action":{"type":"string","enum":["read","add_cell","edit_cell","delete_cell"]},"cell_index":{"type":"integer"},"cell_type":{"type":"string","enum":["code","markdown"]},"source":{"type":"string"}},"required":["file_path","action"]}`)
}

func (n *NotebookEditTool) Run(ctx context.Context, input json.RawMessage) (*tool.ToolResult, error) {
	var in notebookInput
	if err := json.Unmarshal(input, &in); err != nil {
		return nil, fmt.Errorf("invalid notebook input: %w", err)
	}
	if in.FilePath == "" {
		return &tool.ToolResult{Content: "file_path is required", IsError: true}, nil
	}
	if in.Action == "" {
		return &tool.ToolResult{Content: "action is required", IsError: true}, nil
	}

	switch in.Action {
	case "read":
		return notebookRead(in.FilePath)
	case "add_cell":
		return notebookAddCell(in)
	case "edit_cell":
		return notebookEditCell(in)
	case "delete_cell":
		return notebookDeleteCell(in)
	default:
		return &tool.ToolResult{Content: fmt.Sprintf("unknown action: %s", in.Action), IsError: true}, nil
	}
}

// loadNotebook reads and parses a notebook file, or returns a new empty notebook if the file does not exist.
func loadNotebook(path string) (*Notebook, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Notebook{
				Metadata:      map[string]any{},
				NBFormat:      4,
				NBFormatMinor: 5,
				Cells:         []Cell{},
			}, nil
		}
		return nil, err
	}
	var nb Notebook
	if err := json.Unmarshal(data, &nb); err != nil {
		return nil, fmt.Errorf("invalid notebook JSON: %w", err)
	}
	return &nb, nil
}

// saveNotebook writes the notebook to disk as indented JSON.
func saveNotebook(path string, nb *Notebook) error {
	data, err := json.MarshalIndent(nb, "", " ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

// sourceToLines splits a source string into per-line elements for notebook storage.
func sourceToLines(s string) []string {
	if s == "" {
		return []string{}
	}
	lines := strings.Split(s, "\n")
	result := make([]string, len(lines))
	for i, line := range lines {
		if i < len(lines)-1 {
			result[i] = line + "\n"
		} else {
			result[i] = line
		}
	}
	return result
}

func notebookRead(path string) (*tool.ToolResult, error) {
	nb, err := loadNotebook(path)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error loading notebook: %s", err), IsError: true}, nil
	}

	if len(nb.Cells) == 0 {
		return &tool.ToolResult{Content: fmt.Sprintf("Notebook %s: 0 cells", path)}, nil
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "Notebook %s: %d cells\n", path, len(nb.Cells))
	for i, c := range nb.Cells {
		src := strings.Join(c.Source, "")
		preview := src
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}
		preview = strings.ReplaceAll(preview, "\n", "\n   ")
		fmt.Fprintf(&buf, "\n[%d] %s:\n   %s\n", i, c.CellType, preview)
	}
	return &tool.ToolResult{Content: buf.String()}, nil
}

func notebookAddCell(in notebookInput) (*tool.ToolResult, error) {
	nb, err := loadNotebook(in.FilePath)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error loading notebook: %s", err), IsError: true}, nil
	}

	cellType := in.CellType
	if cellType == "" {
		cellType = "code"
	}

	cell := Cell{
		CellType: cellType,
		Source:   sourceToLines(in.Source),
		Metadata: map[string]any{},
	}
	if cellType == "code" {
		cell.Outputs = []any{}
	}

	idx := in.CellIndex
	if idx < 0 || idx > len(nb.Cells) {
		idx = len(nb.Cells)
	}

	// Insert at index
	nb.Cells = append(nb.Cells, Cell{})
	copy(nb.Cells[idx+1:], nb.Cells[idx:])
	nb.Cells[idx] = cell

	if err := saveNotebook(in.FilePath, nb); err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error saving notebook: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: fmt.Sprintf("Added %s cell at index %d", cellType, idx)}, nil
}

func notebookEditCell(in notebookInput) (*tool.ToolResult, error) {
	nb, err := loadNotebook(in.FilePath)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error loading notebook: %s", err), IsError: true}, nil
	}

	if in.CellIndex < 0 || in.CellIndex >= len(nb.Cells) {
		return &tool.ToolResult{Content: fmt.Sprintf("cell_index %d out of range (0-%d)", in.CellIndex, len(nb.Cells)-1), IsError: true}, nil
	}

	nb.Cells[in.CellIndex].Source = sourceToLines(in.Source)
	if in.CellType != "" {
		nb.Cells[in.CellIndex].CellType = in.CellType
	}

	if err := saveNotebook(in.FilePath, nb); err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error saving notebook: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: fmt.Sprintf("Edited cell %d", in.CellIndex)}, nil
}

func notebookDeleteCell(in notebookInput) (*tool.ToolResult, error) {
	nb, err := loadNotebook(in.FilePath)
	if err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error loading notebook: %s", err), IsError: true}, nil
	}

	if in.CellIndex < 0 || in.CellIndex >= len(nb.Cells) {
		return &tool.ToolResult{Content: fmt.Sprintf("cell_index %d out of range (0-%d)", in.CellIndex, len(nb.Cells)-1), IsError: true}, nil
	}

	nb.Cells = append(nb.Cells[:in.CellIndex], nb.Cells[in.CellIndex+1:]...)

	if err := saveNotebook(in.FilePath, nb); err != nil {
		return &tool.ToolResult{Content: fmt.Sprintf("error saving notebook: %s", err), IsError: true}, nil
	}

	return &tool.ToolResult{Content: fmt.Sprintf("Deleted cell %d", in.CellIndex)}, nil
}
