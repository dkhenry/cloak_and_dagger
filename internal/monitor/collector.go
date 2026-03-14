package monitor

import (
<<<<<<< HEAD
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/common/expfmt"
=======
	"bufio"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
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
<<<<<<< HEAD
		// Append /metrics if not already present, though testenv does this, the main app might not
		TargetURL: strings.TrimRight(targetURL, "/") + "/metrics",
=======
		TargetURL: normalizeMetricsURL(targetURL),
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second, // Fast timeout for monitoring
		},
	}
}

// SetTargetURL allows updating the target URL
func (c *Collector) SetTargetURL(url string) {
<<<<<<< HEAD
	c.TargetURL = strings.TrimRight(url, "/") + "/metrics"
=======
	c.TargetURL = normalizeMetricsURL(url)
}

func normalizeMetricsURL(targetURL string) string {
	trimmed := strings.TrimRight(targetURL, "/")
	if strings.HasSuffix(trimmed, "/metrics") {
		return trimmed
	}
	return trimmed + "/metrics"
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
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

<<<<<<< HEAD
	var parser expfmt.TextParser
	metricFamilies, err := parser.TextToMetricFamilies(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metrics: %w", err)
	}

=======
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	samples := &Samples{
		Timestamp: time.Now(),
	}

<<<<<<< HEAD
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
=======
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		switch {
		case strings.HasPrefix(line, "process_cpu_usage "):
			value, err := parseMetricValue(line)
			if err != nil {
				return nil, fmt.Errorf("failed to parse process_cpu_usage: %w", err)
			}
			samples.CPUUsage = value * 100
		case strings.HasPrefix(line, "jvm_memory_used_bytes{"):
			value, err := parseMetricValue(line)
			if err != nil {
				return nil, fmt.Errorf("failed to parse jvm_memory_used_bytes: %w", err)
			}
			if strings.Contains(line, `area="heap"`) {
				samples.JVMHeap += value
			} else if strings.Contains(line, `area="nonheap"`) || strings.Contains(line, `area="non-heap"`) {
				samples.JVMNonHeap += value
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed reading metrics: %w", err)
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
	}

	return samples, nil
}
<<<<<<< HEAD
=======

func parseMetricValue(line string) (float64, error) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return 0, fmt.Errorf("invalid metric line: %s", line)
	}
	return strconv.ParseFloat(fields[len(fields)-1], 64)
}
>>>>>>> cascade/read-tasks-md-and-beging-the-d14c42
