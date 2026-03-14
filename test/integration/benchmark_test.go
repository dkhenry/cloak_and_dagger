package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/benchmark"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/client"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/config"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/monitor"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/report"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/storage"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/testenv"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/tui"
	"github.com/keycloak-benchmark/keycloak-benchmark/pkg/types"
	"github.com/stretchr/testify/require"
)

func TestFullBenchmarkRun(t *testing.T) {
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

	// 1. Config
	tempDir := t.TempDir()
	outputFile := filepath.Join(tempDir, "result.json")

	cfg := config.NewDefaultConfig()
	cfg.KeycloakURL = env.BaseURL
	cfg.MetricsURL = env.MetricsURL
	cfg.AdminUsername = env.AdminUser
	cfg.AdminPassword = env.AdminPass
	cfg.LoadParameter = 1
	cfg.Concurrency = 2
	cfg.RequestRate = 10
	cfg.Duration = 5 * time.Second // Short duration for test
	cfg.RampUp = 1 * time.Second
	cfg.RampDown = 1 * time.Second
	cfg.OutputFile = outputFile

	// 2. Setup
	adminClient := client.NewAdminClient(cfg.KeycloakURL, cfg.AdminUsername, cfg.AdminPassword)
	err = adminClient.Login(ctx)
	require.NoError(t, err)

	err = benchmark.Bootstrap(ctx, adminClient, cfg)
	require.NoError(t, err)

	realms := []string{"benchmark-realm-0"}
	users := map[string][]string{
		"benchmark-realm-0": {"user-0", "user-1"},
	}

	metricsChan := make(chan tui.MetricsMsg, 100)
	go func() {
		// drain metrics chan
		for range metricsChan {
		}
	}()

	engine := benchmark.NewEngine(cfg, metricsChan)
	engine.SetFixtures(realms, users)

<<<<<<< HEAD
	coordinator := monitor.NewCoordinator(cfg.KeycloakURL, metricsChan)
=======
	coordinator := monitor.NewCoordinator(cfg.MetricsURL, metricsChan)
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	err = coordinator.Start(ctx)
	require.NoError(t, err)

	// 3. Run
	err = engine.Run(ctx)
	require.NoError(t, err)

	// 4. Gather & Aggregate
	samples := coordinator.GetSamples()
	reqs, errs, latencies := engine.GetStats()

	summary := report.Aggregate(cfg.Duration, reqs, errs, latencies, samples)
	require.Greater(t, reqs, int64(0))
	require.Equal(t, int64(0), errs)

	tsData := types.TimeSeriesData{
		Timestamps: make([]time.Time, len(samples)),
		CPUUsage:   make([]float64, len(samples)),
		JVMHeap:    make([]float64, len(samples)),
		JVMNonHeap: make([]float64, len(samples)),
	}

	res := &types.BenchmarkResult{
		Metadata: types.Metadata{
			Timestamp: time.Now(),
			Version:   "test",
			TargetURL: cfg.KeycloakURL,
		},
		Config:     cfg,
		Summary:    summary,
		TimeSeries: tsData,
	}

	// 5. Storage
	err = storage.Save(cfg.OutputFile, res)
	require.NoError(t, err)

	require.FileExists(t, cfg.OutputFile)

	loaded, err := storage.Load(cfg.OutputFile)
	require.NoError(t, err)
	require.Equal(t, res.Metadata.TargetURL, loaded.Metadata.TargetURL)
	require.Equal(t, res.Summary.TotalRequests, loaded.Summary.TotalRequests)

	// Cleanup
	close(metricsChan)
	_ = os.Remove(cfg.OutputFile)
}
