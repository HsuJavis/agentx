package config

import (
	"encoding/json"
	"os"
)

type PermissionMode string

const (
	PermissionAllow     PermissionMode = "allow"
	PermissionDeny      PermissionMode = "deny"
	PermissionAsk       PermissionMode = "ask"
	PermissionBypassAll PermissionMode = "bypass_all"
)

type Permissions struct {
	DefaultMode PermissionMode        `json:"default_mode"`
	Tools       map[string]Permission `json:"tools,omitempty"`
}

type Permission struct {
	Mode         PermissionMode `json:"mode"`
	AllowedPaths []string       `json:"allowed_paths,omitempty"`
}

type Config struct {
	Version     int         `json:"version"`
	APIKey      string      `json:"api_key,omitempty"`
	Model       string      `json:"model"`
	MaxTokens   int         `json:"max_tokens"`
	MaxTurns    int         `json:"max_turns"`
	Theme       string      `json:"theme"`
	DataDir     string      `json:"data_dir,omitempty"`
	Permissions Permissions `json:"permissions"`
}

func DefaultConfig() Config {
	return Config{
		Version:   1,
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 16384,
		MaxTurns:  10,
		Theme:     "dark",
		Permissions: Permissions{
			DefaultMode: PermissionAsk,
		},
	}
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return Config{}, err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Save(cfg Config, path string) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
