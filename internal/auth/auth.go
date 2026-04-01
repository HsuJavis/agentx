// Package auth handles authentication for AgentX, supporting both API key
// and OAuth subscription-based access.
package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/javis/agentx/internal/config"
)

// Method represents the authentication method in use.
type Method string

const (
	MethodAPIKey Method = "api_key"
	MethodOAuth  Method = "oauth"
)

// Credentials holds resolved authentication credentials.
type Credentials struct {
	Method      Method `json:"method"`
	APIKey      string `json:"api_key,omitempty"`
	AccessToken string `json:"access_token,omitempty"`
	OAuthToken  *Token `json:"-"`
}

// Token holds OAuth token data persisted to disk.
type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
	Scope        string    `json:"scope,omitempty"`
}

func (t *Token) Expired() bool {
	return time.Now().After(t.ExpiresAt.Add(-30 * time.Second))
}

// Resolve determines the authentication credentials to use based on config,
// flags, and environment variables. Priority:
//  1. Explicit API key (flag or config)
//  2. ANTHROPIC_API_KEY env var
//  3. Stored OAuth token (from previous login)
//  4. ANTHROPIC_AUTH_TOKEN env var (bearer token)
func Resolve(cfg *config.Config, flagAPIKey string) (*Credentials, error) {
	// 1. Explicit API key from flag
	if flagAPIKey != "" {
		return &Credentials{Method: MethodAPIKey, APIKey: flagAPIKey}, nil
	}

	// 2. API key from config
	if cfg.APIKey != "" {
		return &Credentials{Method: MethodAPIKey, APIKey: cfg.APIKey}, nil
	}

	// 3. ANTHROPIC_API_KEY env var
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		return &Credentials{Method: MethodAPIKey, APIKey: key}, nil
	}

	// 4. Stored OAuth token
	token, err := LoadToken()
	if err == nil && token != nil {
		return &Credentials{
			Method:      MethodOAuth,
			AccessToken: token.AccessToken,
			OAuthToken:  token,
		}, nil
	}

	// 5. ANTHROPIC_AUTH_TOKEN env var (bearer token)
	if tok := os.Getenv("ANTHROPIC_AUTH_TOKEN"); tok != "" {
		return &Credentials{Method: MethodOAuth, AccessToken: tok}, nil
	}

	return nil, fmt.Errorf("no authentication found — run `agentx login` or set ANTHROPIC_API_KEY")
}

// --- Token storage ---

func tokenPath() string {
	return filepath.Join(config.ConfigDir(), "oauth_token.json")
}

// SaveToken persists an OAuth token to disk.
func SaveToken(token *Token) error {
	dir := filepath.Dir(tokenPath())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tokenPath(), data, 0o600)
}

// LoadToken reads a stored OAuth token from disk.
func LoadToken() (*Token, error) {
	data, err := os.ReadFile(tokenPath())
	if err != nil {
		return nil, err
	}
	var token Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

// ClearToken removes the stored OAuth token.
func ClearToken() error {
	if err := os.Remove(tokenPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
