package monitor

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/common/expfmt"
)

// Samples represent a single point in time snapshot of system metrics
type Samples struct {
	Timestamp  time.Time
	CPUUsage   float64
	JVMHeap    float64 // in bytes
	JVMNonHeap float64 // in bytes
}

// Collector is responsible for gathering metrics from a Keycloak instance
type Collector struct {
	TargetURL  string
	HTTPClient *http.Client
}

// NewCollector creates a new metrics collector
func NewCollector(targetURL string) *Collector {
	return &Collector{
		// Append /metrics if not already present, though testenv does this, the main app might not
		TargetURL: strings.TrimRight(targetURL, "/") + "/metrics",
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second, // Fast timeout for monitoring
		},
	}
}

// SetTargetURL allows updating the target URL
func (c *Collector) SetTargetURL(url string) {
	c.TargetURL = strings.TrimRight(url, "/") + "/metrics"
}

// Collect fetches the current metrics from Keycloak
func (c *Collector) Collect(ctx context.Context) (*Samples, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.TargetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch metrics: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("metrics endpoint returned status: %d", resp.StatusCode)
	}

	var parser expfmt.TextParser
	metricFamilies, err := parser.TextToMetricFamilies(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metrics: %w", err)
	}

	samples := &Samples{
		Timestamp: time.Now(),
	}

	// Parse specific JVM metrics we care about
	if family, ok := metricFamilies["process_cpu_usage"]; ok && len(family.Metric) > 0 {
		if family.Metric[0].Gauge != nil {
			samples.CPUUsage = *family.Metric[0].Gauge.Value * 100 // Convert to percentage
		}
	}

	if family, ok := metricFamilies["jvm_memory_used_bytes"]; ok {
		for _, m := range family.Metric {
			if m.Gauge == nil {
				continue
			}
			
			// Check area label to distinguish heap vs non-heap
			isHeap := false
			for _, label := range m.Label {
				if *label.Name == "area" && *label.Value == "heap" {
					isHeap = true
					break
				}
			}

			if isHeap {
				samples.JVMHeap += *m.Gauge.Value
			} else {
				samples.JVMNonHeap += *m.Gauge.Value
			}
		}
	}

	return samples, nil
}
