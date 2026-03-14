package integration

import (
	"context"
	"testing"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/client"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/testenv"
	"github.com/stretchr/testify/require"
)

func TestAdminClientWorkflows(t *testing.T) {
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	env, err := testenv.StartKeycloak(ctx)
	require.NoError(t, err)
	defer env.Terminate(context.Background())

	adminClient := client.NewAdminClient(env.BaseURL, env.AdminUser, env.AdminPass)

	// Test Login
	err = adminClient.Login(ctx)
	require.NoError(t, err, "Admin client should login successfully")

	// Test Create Realm
	realmName := "test-realm"
	err = adminClient.CreateRealm(ctx, realmName)
	require.NoError(t, err, "Should create realm successfully")

	// Test Create Client
	clientId := "test-client"
	err = adminClient.CreateClient(ctx, realmName, clientId)
	require.NoError(t, err, "Should create client successfully")

	// Test Create User
	username := "test-user"
	password := "test-pass"
	err = adminClient.CreateUser(ctx, realmName, username, password)
	require.NoError(t, err, "Should create user successfully")
}
