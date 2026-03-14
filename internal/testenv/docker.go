package testenv

import (
	"context"
	"errors"
	"fmt"

	"github.com/docker/docker/client"
)

// CheckDockerProvider ensures Docker is available before tests run.
func CheckDockerProvider() error {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return fmt.Errorf("could not create docker client: %w", err)
	}
	defer cli.Close()

	_, err = cli.Ping(context.Background())
	if err != nil {
		return errors.New("docker is not available or not running")
	}
	return nil
}

// RequireDocker skips the test or fails if Docker is not available.
// In our case, we fail hard if integration tests are invoked without Docker.
func RequireDocker() error {
	err := CheckDockerProvider()
	if err != nil {
		return fmt.Errorf("PREFLIGHT FAILED: integration tests require docker: %w", err)
	}
	return nil
}
