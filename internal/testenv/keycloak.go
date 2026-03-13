package testenv

import (
	"context"
	"fmt"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	DefaultKeycloakImage = "quay.io/keycloak/keycloak:latest"
	DefaultAdminUsername = "admin"
	DefaultAdminPassword = "admin"
)

type KeycloakEnv struct {
	Container    testcontainers.Container
	BaseURL      string
	MetricsURL   string
	AdminUser    string
	AdminPass    string
	realmCreated bool
}

// StartKeycloak starts a Keycloak container for testing.
// It configures the admin user and enables the health and metrics endpoints.
func StartKeycloak(ctx context.Context) (*KeycloakEnv, error) {
	req := testcontainers.ContainerRequest{
		Image:        DefaultKeycloakImage,
		ExposedPorts: []string{"8080/tcp", "9000/tcp"},
		Env: map[string]string{
			"KEYCLOAK_ADMIN":          DefaultAdminUsername,
			"KEYCLOAK_ADMIN_PASSWORD": DefaultAdminPassword,
		},
		Cmd: []string{
			"start-dev",
			"--metrics-enabled=true",
			"--health-enabled=true",
		},
		WaitingFor: wait.ForHTTP("/health/ready").WithPort("9000/tcp").WithStartupTimeout(2 * time.Minute),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start keycloak container: %w", err)
	}

	// Get the mapped port for 8080 (main traffic)
	mappedPort8080, err := container.MappedPort(ctx, "8080")
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port 8080: %w", err)
	}

	// Get the mapped port for 9000 (management/metrics)
	mappedPort9000, err := container.MappedPort(ctx, "9000")
	if err != nil {
		return nil, fmt.Errorf("failed to get mapped port 9000: %w", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get container host: %w", err)
	}

	return &KeycloakEnv{
		Container:  container,
		BaseURL:    fmt.Sprintf("http://%s:%s", host, mappedPort8080.Port()),
		MetricsURL: fmt.Sprintf("http://%s:%s/metrics", host, mappedPort9000.Port()),
		AdminUser:  DefaultAdminUsername,
		AdminPass:  DefaultAdminPassword,
	}, nil
}

// Terminate stops and removes the Keycloak container.
func (env *KeycloakEnv) Terminate(ctx context.Context) error {
	if env.Container != nil {
		return env.Container.Terminate(ctx)
	}
	return nil
}
