package monitor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/tui"
)

// Coordinator manages the monitoring loop during a benchmark run
type Coordinator struct {
	collector   *Collector
	metricsChan chan<- tui.MetricsMsg
	samples     []*Samples
	mu          sync.RWMutex
	errChan     chan error
}

// NewCoordinator creates a new monitoring coordinator
func NewCoordinator(targetURL string, metricsChan chan<- tui.MetricsMsg) *Coordinator {
	return &Coordinator{
		collector:   NewCollector(targetURL),
		metricsChan: metricsChan,
		samples:     make([]*Samples, 0),
		errChan:     make(chan error, 1),
	}
}

// Start begins the monitoring loop, sampling every 1 second
func (c *Coordinator) Start(ctx context.Context) error {
	ticker := time.NewTicker(1 * time.Second)

	// Do an initial collection to fail fast if metrics are unavailable
	sample, err := c.collector.Collect(ctx)
	if err != nil {
		return fmt.Errorf("initial metrics collection failed, ensure metrics are enabled on target: %w", err)
	}
	c.recordSample(sample)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sample, err := c.collector.Collect(ctx)
				if err != nil {
					select {
					case c.errChan <- fmt.Errorf("metrics collection failed: %w", err):
					default:
					}
					return
				}
				c.recordSample(sample)
				c.streamToDashboard(sample)
			}
		}
	}()

	return nil
}

// Error returns a channel that will receive an error if the monitoring loop fails
func (c *Coordinator) Error() <-chan error {
	return c.errChan
}

// GetSamples returns all recorded samples
func (c *Coordinator) GetSamples() []*Samples {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Return a copy to avoid race conditions
	copied := make([]*Samples, len(c.samples))
	copy(copied, c.samples)
	return copied
}

func (c *Coordinator) recordSample(sample *Samples) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.samples = append(c.samples, sample)
}

func (c *Coordinator) streamToDashboard(sample *Samples) {
	if c.metricsChan == nil {
		return
	}

	// We only send the system metrics part, the engine sends the workload part
	// This is a partial update, but our TUI might need a combined message.
	// For now, let's send a partial update that the TUI will merge or we rely on the engine to merge.
	// Actually, Bubble Tea might process messages sequentially. Let's define a SystemMetricsMsg.
}
