package benchmark

import (
	"context"
	"fmt"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/client"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/config"
)

const benchmarkClientSecret = "benchmark-client-secret"

// Bootstrap sets up Keycloak with the necessary realms, clients, and users based on the load configuration.
func Bootstrap(ctx context.Context, adminClient *client.AdminClient, cfg *config.Config) error {
	// Scaling rules based on LoadParameter
	// For example: 1 realm per 10 load, at least 1
	numRealms := cfg.LoadParameter / 10
	if numRealms < 1 {
		numRealms = 1
	}

	// 1 client per realm for simplicity, or scale it too
	numClientsPerRealm := 1

	// Users scale with concurrency or load
	numUsers := cfg.LoadParameter * 2
	if numUsers < cfg.Concurrency {
		numUsers = cfg.Concurrency
	}

	for i := 0; i < numRealms; i++ {
		realmName := fmt.Sprintf("benchmark-realm-%d", i)
		if err := adminClient.CreateRealm(ctx, realmName); err != nil {
			return fmt.Errorf("failed to create realm %s: %w", realmName, err)
		}

		for j := 0; j < numClientsPerRealm; j++ {
			clientId := fmt.Sprintf("benchmark-client-%d", j)
			if err := adminClient.CreateClient(ctx, realmName, clientId, benchmarkClientSecret); err != nil {
				return fmt.Errorf("failed to create client %s in realm %s: %w", clientId, realmName, err)
			}
		}

		usersPerRealm := numUsers / numRealms
		if usersPerRealm < 1 {
			usersPerRealm = 1
		}

		for k := 0; k < usersPerRealm; k++ {
			username := fmt.Sprintf("user-%d", k)
			password := "password" // default password for benchmark users
			if err := adminClient.CreateUser(ctx, realmName, username, password); err != nil {
				return fmt.Errorf("failed to create user %s in realm %s: %w", username, realmName, err)
			}
		}
	}

	return nil
}
