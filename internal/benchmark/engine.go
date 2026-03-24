package benchmark

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/client"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/config"
	"github.com/keycloak-benchmark/keycloak-benchmark/internal/tui"
)

const maxRetainedOperations = 5000

const invalidJWTToken = "invalid.jwt.token"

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

	latenciesMu sync.Mutex
	latencies   []time.Duration
	opsMu       sync.Mutex
	operations  []tui.OperationSample
	rpsMu       sync.Mutex
	rpsBuckets  map[int64]int64
}

// NewEngine creates a new benchmark engine
func NewEngine(cfg *config.Config, metricsChan chan<- tui.MetricsMsg) *Engine {
	return &Engine{
		cfg:         cfg,
		metricsChan: metricsChan,
		errChan:     make(chan error, 1),
		users:       make(map[string][]string),
		rpsBuckets:  make(map[int64]int64),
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

	oidcClient := client.NewOIDCClient(e.cfg.KeycloakURL, realm, clientID, benchmarkClientSecret)

	// Simple rate limiting
	ticker := time.NewTicker(time.Second / time.Duration(e.cfg.RequestRate/e.cfg.Concurrency))
	defer ticker.Stop()

	var accessToken string
	var refreshToken string

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			start := time.Now()

			var err error
			var statusCode int
			var operation string
			tokenUsed := accessToken
			if refreshToken == "" {
				operation = "login"
				var resp *client.TokenResponse
				resp, statusCode, err = oidcClient.Login(ctx, username, password)
				if err == nil {
					accessToken = resp.AccessToken
					refreshToken = resp.RefreshToken
					tokenUsed = accessToken
				}
			} else {
				r := rand.Float32()
				switch {
				case r < 0.80:
					operation = "validate"
					var valid bool
					valid, statusCode, err = oidcClient.ValidateToken(ctx, accessToken)
					if err == nil && !valid {
						err = fmt.Errorf("validate returned invalid for active token")
					}
				case r < 0.81:
					operation = "validate-invalid"
					tokenUsed = invalidJWTToken
					var valid bool
					valid, statusCode, err = oidcClient.ValidateToken(ctx, invalidJWTToken)
					if err == nil && valid {
						err = fmt.Errorf("validate unexpectedly accepted invalid JWT")
					}
				case r < 0.96:
					operation = "refresh"
					var resp *client.TokenResponse
					resp, statusCode, err = oidcClient.RefreshToken(ctx, refreshToken)
					if err == nil {
						accessToken = resp.AccessToken
						refreshToken = resp.RefreshToken
						tokenUsed = accessToken
					}
				default:
					operation = "logout"
					tokenUsed = refreshToken
					statusCode, err = oidcClient.Logout(ctx, refreshToken)
					if err == nil {
						accessToken = ""
						refreshToken = ""
					}
				}
			}

			latency := time.Since(start)
			e.recordRequest(tui.OperationSample{
				Timestamp:  time.Now(),
				Operation:  operation,
				Token:      formatTokenPreview(tokenUsed),
				Data:       fmt.Sprintf("%s/%s %s", realm, username, clientID),
				Latency:    latency,
				ReturnCode: statusCode,
			}, err)

			if err != nil {
				e.failFast(fmt.Errorf("keycloak operation failed: %w", err))
				return
			}
		}
	}
}

func (e *Engine) recordRequest(sample tui.OperationSample, err error) {
	sample.Sequence = e.requests.Add(1)
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		e.errors.Add(1)
	}

	e.latenciesMu.Lock()
	e.latencies = append(e.latencies, sample.Latency)
	e.latenciesMu.Unlock()

	e.opsMu.Lock()
	e.operations = append(e.operations, sample)
	if len(e.operations) > maxRetainedOperations {
		trimmed := make([]tui.OperationSample, maxRetainedOperations)
		copy(trimmed, e.operations[len(e.operations)-maxRetainedOperations:])
		e.operations = trimmed
	}
	e.opsMu.Unlock()

	second := sample.Timestamp.Unix()
	e.rpsMu.Lock()
	e.rpsBuckets[second]++
	for bucket := range e.rpsBuckets {
		if bucket < second-120 {
			delete(e.rpsBuckets, bucket)
		}
	}
	e.rpsMu.Unlock()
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

func (e *Engine) GetRecentOperations(maxEntriesPerSecond int) []tui.OperationSample {
	e.opsMu.Lock()
	ops := make([]tui.OperationSample, len(e.operations))
	copy(ops, e.operations)
	e.opsMu.Unlock()

	if maxEntriesPerSecond <= 0 || len(ops) == 0 {
		return nil
	}

	sampled := make([]tui.OperationSample, 0, len(ops))
	for start := 0; start < len(ops); {
		second := ops[start].Timestamp.Unix()
		end := start + 1
		for end < len(ops) && ops[end].Timestamp.Unix() == second {
			end++
		}

		group := ops[start:end]
		if len(group) <= maxEntriesPerSecond {
			sampled = append(sampled, group...)
		} else {
			for i := 0; i < maxEntriesPerSecond; i++ {
				index := 0
				if maxEntriesPerSecond > 1 {
					index = i * (len(group) - 1) / (maxEntriesPerSecond - 1)
				}
				sampled = append(sampled, group[index])
			}
		}

		start = end
	}

	return sampled
}

func (e *Engine) GetRPSHistory(points int) []float64 {
	if points <= 0 {
		return nil
	}

	history := make([]float64, points)
	now := time.Now().Unix()

	e.rpsMu.Lock()
	for i := 0; i < points; i++ {
		second := now - int64(points-1-i)
		history[i] = float64(e.rpsBuckets[second])
	}
	e.rpsMu.Unlock()

	return history
}

func formatTokenPreview(token string) string {
	if token == "" {
		return "-"
	}

	runes := []rune(token)
	if len(runes) <= 16 {
		return token
	}

	return string(runes[:8]) + "…" + string(runes[len(runes)-8:])
}
