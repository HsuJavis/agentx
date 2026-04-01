package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// OAuthConfig holds the OAuth provider settings.
type OAuthConfig struct {
	ClientID         string
	AuthorizeURL     string
	TokenURL         string
	DeviceCodeURL    string
	Scopes           []string
	Audience         string
}

// DefaultOAuthConfig returns the default Anthropic OAuth configuration.
func DefaultOAuthConfig() OAuthConfig {
	return OAuthConfig{
		ClientID:      envOr("AGENTX_OAUTH_CLIENT_ID", "agentx-cli"),
		AuthorizeURL:  envOr("AGENTX_OAUTH_AUTHORIZE_URL", "https://console.anthropic.com/oauth/authorize"),
		TokenURL:      envOr("AGENTX_OAUTH_TOKEN_URL", "https://console.anthropic.com/oauth/token"),
		DeviceCodeURL: envOr("AGENTX_OAUTH_DEVICE_CODE_URL", "https://console.anthropic.com/oauth/device/code"),
		Scopes:        []string{"messages:write", "messages:read"},
		Audience:      "https://api.anthropic.com",
	}
}

// DeviceCodeResponse is returned when initiating the device code flow.
type DeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// TokenResponse is the OAuth token endpoint response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	Error        string `json:"error,omitempty"`
	ErrorDesc    string `json:"error_description,omitempty"`
}

// RequestDeviceCode initiates the OAuth device authorization flow.
func RequestDeviceCode(ctx context.Context, cfg OAuthConfig) (*DeviceCodeResponse, error) {
	form := url.Values{
		"client_id": {cfg.ClientID},
		"scope":     {strings.Join(cfg.Scopes, " ")},
	}
	if cfg.Audience != "" {
		form.Set("audience", cfg.Audience)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.DeviceCodeURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting device code: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("device code request failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var dcr DeviceCodeResponse
	if err := json.Unmarshal(body, &dcr); err != nil {
		return nil, fmt.Errorf("parsing device code response: %w", err)
	}
	return &dcr, nil
}

// PollForToken polls the token endpoint until the user completes authorization
// or the device code expires.
func PollForToken(ctx context.Context, cfg OAuthConfig, deviceCode string, interval int) (*Token, error) {
	if interval < 1 {
		interval = 5
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			token, err := exchangeDeviceCode(ctx, cfg, deviceCode)
			if err != nil {
				return nil, err
			}
			if token != nil {
				return token, nil
			}
			// token == nil means "authorization_pending", keep polling
		}
	}
}

func exchangeDeviceCode(ctx context.Context, cfg OAuthConfig, deviceCode string) (*Token, error) {
	form := url.Values{
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		"device_code": {deviceCode},
		"client_id":   {cfg.ClientID},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("polling token: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var tr TokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("parsing token response: %w", err)
	}

	switch tr.Error {
	case "":
		// Success
		return &Token{
			AccessToken:  tr.AccessToken,
			RefreshToken: tr.RefreshToken,
			TokenType:    tr.TokenType,
			ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
			Scope:        tr.Scope,
		}, nil
	case "authorization_pending":
		return nil, nil // Keep polling
	case "slow_down":
		return nil, nil // Keep polling (caller should back off, interval handles this)
	case "expired_token":
		return nil, fmt.Errorf("device code expired — please run `agentx login` again")
	case "access_denied":
		return nil, fmt.Errorf("authorization denied by user")
	default:
		return nil, fmt.Errorf("oauth error: %s — %s", tr.Error, tr.ErrorDesc)
	}
}

// RefreshAccessToken uses a refresh token to obtain a new access token.
func RefreshAccessToken(ctx context.Context, cfg OAuthConfig, refreshToken string) (*Token, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {cfg.ClientID},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("refreshing token: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token refresh failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var tr TokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("parsing refresh response: %w", err)
	}

	rToken := refreshToken
	if tr.RefreshToken != "" {
		rToken = tr.RefreshToken
	}

	return &Token{
		AccessToken:  tr.AccessToken,
		RefreshToken: rToken,
		TokenType:    tr.TokenType,
		ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
		Scope:        tr.Scope,
	}, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
