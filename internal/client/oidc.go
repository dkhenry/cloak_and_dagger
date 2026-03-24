package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OIDCClient handles user-facing OIDC workflows for benchmarking
type OIDCClient struct {
	BaseURL      string
	Realm        string
	ClientID     string
	ClientSecret string
	HTTPClient   *http.Client
}

// NewOIDCClient creates a new client for OIDC flows
func NewOIDCClient(baseURL, realm, clientID, clientSecret string) *OIDCClient {
	return &OIDCClient{
		BaseURL:      strings.TrimRight(baseURL, "/"),
		Realm:        realm,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// Login authenticates a user using the resource owner password credentials grant
func (c *OIDCClient) Login(ctx context.Context, username, password string) (*TokenResponse, int, error) {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("username", username)
	data.Set("password", password)
	data.Set("grant_type", "password")
	data.Set("scope", "openid")
	if c.ClientSecret != "" {
		data.Set("client_secret", c.ClientSecret)
	}

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, resp.StatusCode, fmt.Errorf("login failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &result, resp.StatusCode, nil
}

// ValidateToken checks whether an access token is active via the OIDC introspection endpoint.
func (c *OIDCClient) ValidateToken(ctx context.Context, accessToken string) (bool, int, error) {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("token", accessToken)
	if c.ClientSecret != "" {
		data.Set("client_secret", c.ClientSecret)
	}

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token/introspect", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return false, 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return false, 0, fmt.Errorf("validate token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, resp.StatusCode, fmt.Errorf("validate token failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, resp.StatusCode, fmt.Errorf("failed to decode validation response: %w", err)
	}

	return payload.Active, resp.StatusCode, nil
}

// RefreshToken gets a new access token using a refresh token
func (c *OIDCClient) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, int, error) {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("refresh_token", refreshToken)
	data.Set("grant_type", "refresh_token")
	data.Set("scope", "openid")
	if c.ClientSecret != "" {
		data.Set("client_secret", c.ClientSecret)
	}

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("refresh token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, resp.StatusCode, fmt.Errorf("refresh token failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &result, resp.StatusCode, nil
}

// Logout ends the user session
func (c *OIDCClient) Logout(ctx context.Context, refreshToken string) (int, error) {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("refresh_token", refreshToken)
	if c.ClientSecret != "" {
		data.Set("client_secret", c.ClientSecret)
	}

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, fmt.Errorf("logout failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return resp.StatusCode, nil
}
