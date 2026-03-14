package client

import (
	"context"
	"encoding/json"
	"fmt"
<<<<<<< HEAD
=======
	"io"
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OIDCClient handles user-facing OIDC workflows for benchmarking
type OIDCClient struct {
	BaseURL    string
	Realm      string
	ClientID   string
	HTTPClient *http.Client
}

// NewOIDCClient creates a new client for OIDC flows
func NewOIDCClient(baseURL, realm, clientID string) *OIDCClient {
	return &OIDCClient{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		Realm:    realm,
		ClientID: clientID,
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
func (c *OIDCClient) Login(ctx context.Context, username, password string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("username", username)
	data.Set("password", password)
	data.Set("grant_type", "password")

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
<<<<<<< HEAD
		return nil, fmt.Errorf("login failed with status: %d", resp.StatusCode)
=======
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("login failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	}

	var result TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &result, nil
}

// RefreshToken gets a new access token using a refresh token
func (c *OIDCClient) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("refresh_token", refreshToken)
	data.Set("grant_type", "refresh_token")

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("refresh token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
<<<<<<< HEAD
		return nil, fmt.Errorf("refresh token failed with status: %d", resp.StatusCode)
=======
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("refresh token failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	}

	var result TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &result, nil
}

// Logout ends the user session
func (c *OIDCClient) Logout(ctx context.Context, refreshToken string) error {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("refresh_token", refreshToken)

	reqURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", c.BaseURL, c.Realm)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
<<<<<<< HEAD
		return fmt.Errorf("logout failed with status: %d", resp.StatusCode)
=======
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("logout failed with status: %d body: %s", resp.StatusCode, strings.TrimSpace(string(body)))
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	}

	return nil
}
