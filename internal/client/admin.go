package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// AdminClient is a simple client for Keycloak Admin API.
type AdminClient struct {
	BaseURL    string
	Username   string
	Password   string
	HTTPClient *http.Client
	token      string
}

// NewAdminClient creates a new AdminClient.
func NewAdminClient(baseURL, username, password string) *AdminClient {
	return &AdminClient{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		Username: username,
		Password: password,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Login authenticates with Keycloak to get an admin token.
func (c *AdminClient) Login(ctx context.Context) error {
	data := url.Values{}
	data.Set("client_id", "admin-cli")
	data.Set("username", c.Username)
	data.Set("password", c.Password)
	data.Set("grant_type", "password")

	reqURL := fmt.Sprintf("%s/realms/master/protocol/openid-connect/token", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login failed with status: %d", resp.StatusCode)
	}

	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode token: %w", err)
	}

	c.token = result.AccessToken
	return nil
}

// CreateRealm creates a new realm.
func (c *AdminClient) CreateRealm(ctx context.Context, realmName string) error {
	payload := map[string]interface{}{
		"id":      realmName,
		"realm":   realmName,
		"enabled": true,
	}
	return c.doAdminPost(ctx, "/admin/realms", payload)
}

// CreateClient creates a new OIDC client in a given realm.
func (c *AdminClient) CreateClient(ctx context.Context, realmName, clientId, clientSecret string) error {
	publicClient := clientSecret == ""
	payload := map[string]interface{}{
		"clientId":                  clientId,
		"enabled":                   true,
		"directAccessGrantsEnabled": true,
		"publicClient":              publicClient,
		"protocol":                  "openid-connect",
	}
	if clientSecret != "" {
		payload["secret"] = clientSecret
	}
	return c.doAdminPost(ctx, fmt.Sprintf("/admin/realms/%s/clients", realmName), payload)
}

// CreateUser creates a new user in a given realm and sets their password.
func (c *AdminClient) CreateUser(ctx context.Context, realmName, username, password string) error {
	payload := map[string]interface{}{
		"username":        username,
		"email":           username + "@example.com",
		"firstName":       "Benchmark",
		"lastName":        "User",
		"enabled":         true,
		"emailVerified":   true,
		"requiredActions": []string{},
		"credentials": []map[string]interface{}{
			{
				"type":      "password",
				"value":     password,
				"temporary": false,
			},
		},
	}
	return c.doAdminPost(ctx, fmt.Sprintf("/admin/realms/%s/users", realmName), payload)
}

func (c *AdminClient) doAdminPost(ctx context.Context, path string, payload interface{}) error {
	if c.token == "" {
		return fmt.Errorf("client not authenticated")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	reqURL := fmt.Sprintf("%s%s", c.BaseURL, path)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		// Keycloak returns 409 Conflict if resource already exists, which we can ignore or handle.
		// For our tests, let's treat 409 as OK since we just want it to exist.
		return fmt.Errorf("admin API error: status %d on %s", resp.StatusCode, path)
	}

	return nil
}
