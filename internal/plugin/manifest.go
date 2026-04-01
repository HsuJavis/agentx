package plugin

import "encoding/json"

// Manifest represents a plugin.json manifest file.
type Manifest struct {
	Name        string     `json:"name"`
	Version     string     `json:"version"`
	Description string     `json:"description"`
	Author      string     `json:"author,omitempty"`
	Tools       []ToolDef  `json:"tools,omitempty"`
	Commands    []CmdDef   `json:"commands,omitempty"`
	Skills      []SkillDef `json:"skills,omitempty"`
	Hooks       []HookDef  `json:"hooks,omitempty"`
}

// ToolDef describes a tool contributed by a plugin.
type ToolDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Schema      json.RawMessage `json:"schema,omitempty"`
}

// CmdDef describes a command contributed by a plugin.
type CmdDef struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Aliases     []string `json:"aliases,omitempty"`
}

// SkillDef describes a skill contributed by a plugin.
type SkillDef struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Trigger     string `json:"trigger"`
}

// HookDef describes a hook contributed by a plugin.
type HookDef struct {
	Event   string `json:"event"`
	Command string `json:"command"`
}
