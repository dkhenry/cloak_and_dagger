package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/benchmark"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/client"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/config"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/monitor"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/report"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/storage"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/tui"
	"github.com/keycloak-benchmark/keycloak-benchmark/pkg/types"
	"github.com/spf13/cobra"
)

var runCfg = config.NewDefaultConfig()

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a Keycloak benchmark",
	Long:  `Execute a benchmarking workload against a Keycloak instance.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runCfg.Validate(); err != nil {
			fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Starting benchmark run...")
		fmt.Printf("Target: %s\n", runCfg.KeycloakURL)
		fmt.Printf("Load: %d, Concurrency: %d, Rate: %d req/s\n", runCfg.LoadParameter, runCfg.Concurrency, runCfg.RequestRate)
		fmt.Printf("Duration: %v (Ramp-up: %v, Ramp-down: %v)\n", runCfg.Duration, runCfg.RampUp, runCfg.RampDown)
		fmt.Printf("Output will be saved to: %s\n\n", runCfg.OutputFile)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		// 1. Setup Admin Client and Bootstrap
		adminClient := client.NewAdminClient(runCfg.KeycloakURL, runCfg.AdminUsername, runCfg.AdminPassword)
		if err := adminClient.Login(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to login as admin: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Bootstrapping Keycloak test fixtures (realms, clients, users)...")
		if err := benchmark.Bootstrap(ctx, adminClient, runCfg); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to bootstrap benchmark: %v\n", err)
			os.Exit(1)
		}

		// Prepare fixtures mapping
		numRealms := runCfg.LoadParameter / 10
		if numRealms < 1 {
			numRealms = 1
		}
		realms := make([]string, 0, numRealms)
		users := make(map[string][]string)

		numUsers := runCfg.LoadParameter * 2
		if numUsers < runCfg.Concurrency {
			numUsers = runCfg.Concurrency
		}
		usersPerRealm := numUsers / numRealms
		if usersPerRealm < 1 {
			usersPerRealm = 1
		}

		for i := 0; i < numRealms; i++ {
			realmName := fmt.Sprintf("benchmark-realm-%d", i)
			realms = append(realms, realmName)
			realmUsers := make([]string, 0, usersPerRealm)
			for j := 0; j < usersPerRealm; j++ {
				realmUsers = append(realmUsers, fmt.Sprintf("user-%d", j))
			}
			users[realmName] = realmUsers
		}

		var metricsChan chan<- tui.MetricsMsg
		var dashboardErrChan <-chan error
		stdinInfo, stdinErr := os.Stdin.Stat()
		stdoutInfo, stdoutErr := os.Stdout.Stat()
		if stdinErr == nil && stdoutErr == nil &&
			(stdinInfo.Mode()&os.ModeCharDevice) != 0 &&
			(stdoutInfo.Mode()&os.ModeCharDevice) != 0 {
			metricsChan, dashboardErrChan = tui.RunDashboard(runCfg.Duration)
		}

		engine := benchmark.NewEngine(runCfg, metricsChan)
		engine.SetFixtures(realms, users)

		coordinator := monitor.NewCoordinator(runCfg.MetricsURL, metricsChan)

		// 2. Start Monitoring
		if err := coordinator.Start(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to start monitoring: %v\n", err)
			os.Exit(1)
		}

		runStarted := time.Now()
		var stopDashboardPublisher context.CancelFunc
		var dashboardPublisherDone chan struct{}
		if metricsChan != nil {
			var dashboardCtx context.Context
			dashboardCtx, stopDashboardPublisher = context.WithCancel(ctx)
			dashboardPublisherDone = make(chan struct{})
			go func() {
				defer close(dashboardPublisherDone)
				ticker := time.NewTicker(1 * time.Second)
				defer ticker.Stop()
				sendDashboardMetrics(metricsChan, buildDashboardMetrics(tui.StatusRunning, runStarted, runCfg.Duration, engine, coordinator, nil))
				for {
					select {
					case <-dashboardCtx.Done():
						return
					case <-ticker.C:
						sendDashboardMetrics(metricsChan, buildDashboardMetrics(tui.StatusRunning, runStarted, runCfg.Duration, engine, coordinator, nil))
					}
				}
			}()
		}

		engineDone := make(chan error, 1)
		go func() {
			engineDone <- engine.Run(ctx)
		}()

		if dashboardErrChan != nil {
			go func() {
				if err := <-dashboardErrChan; err != nil {
					fmt.Fprintf(os.Stderr, "Error running dashboard: %v\n", err)
					cancel()
				}
			}()
		}

		var runErr error
		select {
		case err := <-engineDone:
			if err != nil {
				runErr = fmt.Errorf("benchmark failed: %w", err)
			}
		case err := <-coordinator.Error():
			if err != nil {
				runErr = fmt.Errorf("monitoring failed: %w", err)
			}
		}

		if metricsChan != nil {
			status := tui.StatusCompleted
			if runErr != nil {
				status = tui.StatusError
			}
			sendDashboardMetrics(metricsChan, buildDashboardMetrics(status, runStarted, runCfg.Duration, engine, coordinator, runErr))
		}

		if stopDashboardPublisher != nil {
			stopDashboardPublisher()
			<-dashboardPublisherDone
		}

		cancel()
		if metricsChan != nil {
			close(metricsChan)
		}

		if runErr != nil {
			fmt.Fprintf(os.Stderr, "\n%v\n", runErr)
			os.Exit(1)
		}

		// Gather results
		samples := coordinator.GetSamples()
		reqs, errs, latencies := engine.GetStats()

		summary := report.Aggregate(runCfg.Duration, reqs, errs, latencies, samples)

		tsData := types.TimeSeriesData{
			Timestamps: make([]time.Time, len(samples)),
			CPUUsage:   make([]float64, len(samples)),
			JVMHeap:    make([]float64, len(samples)),
			JVMNonHeap: make([]float64, len(samples)),
		}
		for i, s := range samples {
			tsData.Timestamps[i] = s.Timestamp
			tsData.CPUUsage[i] = s.CPUUsage
			tsData.JVMHeap[i] = s.JVMHeap
			tsData.JVMNonHeap[i] = s.JVMNonHeap
		}

		res := &types.BenchmarkResult{
			Metadata: types.Metadata{
				Timestamp: time.Now(),
				Version:   rootCmd.Version,
				TargetURL: runCfg.KeycloakURL,
			},
			Config:     runCfg,
			Summary:    summary,
			TimeSeries: tsData,
		}

		if err := storage.Save(runCfg.OutputFile, res); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to save results: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Benchmark results saved to %s\n", runCfg.OutputFile)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().StringVar(&runCfg.KeycloakURL, "url", runCfg.KeycloakURL, "Keycloak base URL")
	runCmd.Flags().StringVar(&runCfg.MetricsURL, "metrics-url", runCfg.MetricsURL, "Keycloak metrics URL")
	runCmd.Flags().StringVar(&runCfg.AdminUsername, "username", runCfg.AdminUsername, "Admin username")
	runCmd.Flags().StringVar(&runCfg.AdminPassword, "password", runCfg.AdminPassword, "Admin password")
	runCmd.Flags().IntVar(&runCfg.LoadParameter, "load", runCfg.LoadParameter, "Primary load parameter that scales the benchmark")
	runCmd.Flags().IntVar(&runCfg.Concurrency, "concurrency", runCfg.Concurrency, "Number of concurrent users")
	runCmd.Flags().IntVar(&runCfg.RequestRate, "rate", runCfg.RequestRate, "Target requests per second")
	runCmd.Flags().DurationVar(&runCfg.Duration, "duration", runCfg.Duration, "Total benchmark duration")
	runCmd.Flags().DurationVar(&runCfg.RampUp, "ramp-up", runCfg.RampUp, "Ramp-up duration")
	runCmd.Flags().DurationVar(&runCfg.RampDown, "ramp-down", runCfg.RampDown, "Ramp-down duration")
	runCmd.Flags().StringVar(&runCfg.OutputFile, "output", runCfg.OutputFile, "Path to save the benchmark result file")
}

func buildDashboardMetrics(status tui.BenchmarkStatus, startedAt time.Time, duration time.Duration, engine *benchmark.Engine, coordinator *monitor.Coordinator, runErr error) tui.MetricsMsg {
	elapsed := time.Since(startedAt)
	if elapsed < 0 {
		elapsed = 0
	}

	reqs, errs, latencies := engine.GetStats()
	summaryDuration := elapsed
	if summaryDuration <= 0 {
		summaryDuration = time.Nanosecond
	}
	summary := report.Aggregate(summaryDuration, reqs, errs, latencies, nil)
	rpsHistory := engine.GetRPSHistory(48)
	currentRPS := 0.0
	if len(rpsHistory) > 0 {
		currentRPS = rpsHistory[len(rpsHistory)-1]
	}

	metrics := tui.Metrics{
		Status:        status,
		Elapsed:       elapsed,
		TotalTime:     duration,
		TotalRequests: reqs,
		TotalErrors:   errs,
		RPS:           currentRPS,
		RPSHistory:    rpsHistory,
		LatencyAvg:    summary.LatencyAvg,
		LatencyP95:    summary.LatencyP95,
		LatencyP99:    summary.LatencyP99,
		Operations:    engine.GetRecentOperations(2),
		Error:         runErr,
	}

	samples := coordinator.GetSamples()
	if len(samples) > 0 {
		latestSample := samples[len(samples)-1]
		metrics.CPUUsage = latestSample.CPUUsage
		metrics.JVMHeap = latestSample.JVMHeap / (1024 * 1024)
		metrics.JVMNonHeap = latestSample.JVMNonHeap / (1024 * 1024)
	}

	return tui.MetricsMsg(metrics)
}

func sendDashboardMetrics(metricsChan chan<- tui.MetricsMsg, metrics tui.MetricsMsg) {
	select {
	case metricsChan <- metrics:
	default:
	}
}
