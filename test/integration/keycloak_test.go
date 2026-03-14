package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/testenv"
	"github.com/stretchr/testify/require"
)

func TestKeycloakContainerStarts(t *testing.T) {
<<<<<<< HEAD
=======
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	err := testenv.RequireDocker()
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}

	ctx := context.Background()
	env, err := testenv.StartKeycloak(ctx)
	require.NoError(t, err)
	defer env.Terminate(ctx)

	// Verify the base URL is reachable (we already waited for health in StartKeycloak)
	client := &http.Client{Timeout: 5 * time.Second}
<<<<<<< HEAD
	
=======

>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	// Check metrics endpoint
	resp, err := client.Get(env.MetricsURL)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}
