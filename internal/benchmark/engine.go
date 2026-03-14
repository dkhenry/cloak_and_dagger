package benchmark

import (
	"context"
<<<<<<< HEAD
=======
	"errors"
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/client"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/config"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/tui"
)

// Engine handles the execution of benchmark workloads
type Engine struct {
	cfg         *config.Config
	metricsChan chan<- tui.MetricsMsg
	errChan     chan error

	// Shared state
	realms []string
	users  map[string][]string // realm -> list of users

	// Counters
	requests  atomic.Int64
	errors    atomic.Int64
	startTime time.Time

	// Latency tracking
	latenciesMu sync.Mutex
	latencies   []time.Duration
}

// NewEngine creates a new benchmark engine
func NewEngine(cfg *config.Config, metricsChan chan<- tui.MetricsMsg) *Engine {
	return &Engine{
		cfg:         cfg,
		metricsChan: metricsChan,
		errChan:     make(chan error, 1),
		users:       make(map[string][]string),
	}
}

// SetFixtures configures the engine with the created realms and users
func (e *Engine) SetFixtures(realms []string, users map[string][]string) {
	e.realms = realms
	e.users = users
}

// Run executes the load test
func (e *Engine) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	e.startTime = time.Now()

	var wg sync.WaitGroup

	// Create worker pool based on concurrency
	for i := 0; i < e.cfg.Concurrency; i++ {
		wg.Add(1)
		go e.worker(ctx, &wg)
	}

	// Wait for benchmark duration
	select {
	case <-ctx.Done():
	case <-time.After(e.cfg.Duration):
		cancel() // Stop workers
	case err := <-e.errChan:
		cancel() // Stop workers on error
		return fmt.Errorf("benchmark failed fast: %w", err)
	}

	wg.Wait()
	return nil
}

func (e *Engine) worker(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	// Select a random realm and user to simulate
	if len(e.realms) == 0 {
		e.failFast(fmt.Errorf("no realms configured for benchmark"))
		return
	}

	realm := e.realms[rand.Intn(len(e.realms))]
	users := e.users[realm]
	if len(users) == 0 {
		e.failFast(fmt.Errorf("no users configured in realm %s", realm))
		return
	}

	username := users[rand.Intn(len(users))]
	password := "password"
	clientID := "benchmark-client-0" // simplified for now

	oidcClient := client.NewOIDCClient(e.cfg.KeycloakURL, realm, clientID)

	// Simple rate limiting
	ticker := time.NewTicker(time.Second / time.Duration(e.cfg.RequestRate/e.cfg.Concurrency))
	defer ticker.Stop()

	var refreshToken string

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			start := time.Now()

			// Simple state machine for user session
			var err error
			if refreshToken == "" {
				// Login
				var resp *client.TokenResponse
				resp, err = oidcClient.Login(ctx, username, password)
				if err == nil {
					refreshToken = resp.RefreshToken
				}
			} else {
				// Refresh or Logout
				if rand.Float32() < 0.8 {
					// Refresh
					var resp *client.TokenResponse
					resp, err = oidcClient.RefreshToken(ctx, refreshToken)
					if err == nil {
						refreshToken = resp.RefreshToken
					}
				} else {
					// Logout
					err = oidcClient.Logout(ctx, refreshToken)
					refreshToken = ""
				}
			}

			latency := time.Since(start)
			e.recordRequest(latency, err)

			if err != nil {
				// Fail fast on any Keycloak error
				e.failFast(fmt.Errorf("keycloak operation failed: %w", err))
				return
			}
		}
	}
}

func (e *Engine) recordRequest(latency time.Duration, err error) {
	e.requests.Add(1)
<<<<<<< HEAD
	if err != nil {
=======
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
		e.errors.Add(1)
	}

	e.latenciesMu.Lock()
	e.latencies = append(e.latencies, latency)
	e.latenciesMu.Unlock()
}

func (e *Engine) failFast(err error) {
	select {
	case e.errChan <- err:
	default:
		// Error channel already has an error, ignore this one
	}
}

// GetStats returns the current statistics of the benchmark run
func (e *Engine) GetStats() (int64, int64, []time.Duration) {
	reqs := e.requests.Load()
	errs := e.errors.Load()

	e.latenciesMu.Lock()
	lats := make([]time.Duration, len(e.latencies))
	copy(lats, e.latencies)
	e.latenciesMu.Unlock()

	return reqs, errs, lats
}
