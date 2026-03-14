package types

import (
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/config"
)

// BenchmarkResult represents the complete outcome of a benchmark run
type BenchmarkResult struct {
	SchemaVersion string         `json:"schema_version"`
	Metadata      Metadata       `json:"metadata"`
	Config        *config.Config `json:"config"`
	Summary       Summary        `json:"summary"`
	TimeSeries    TimeSeriesData `json:"time_series"`
}

// Metadata contains information about the run environment
type Metadata struct {
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	TargetURL string    `json:"target_url"`
}

// Summary contains aggregated metrics for the entire run
type Summary struct {
	TotalRequests int64         `json:"total_requests"`
	TotalErrors   int64         `json:"total_errors"`
	Duration      time.Duration `json:"duration"`
	RPS           float64       `json:"rps"`

	// Latency percentiles
	LatencyAvg time.Duration `json:"latency_avg"`
	LatencyP95 time.Duration `json:"latency_p95"`
	LatencyP99 time.Duration `json:"latency_p99"`
	LatencyMax time.Duration `json:"latency_max"`

	// Resource summaries
	AvgCPUUsage   float64 `json:"avg_cpu_usage"`
	MaxCPUUsage   float64 `json:"max_cpu_usage"`
	AvgJVMHeap    float64 `json:"avg_jvm_heap"`
	MaxJVMHeap    float64 `json:"max_jvm_heap"`
	AvgJVMNonHeap float64 `json:"avg_jvm_non_heap"`
	MaxJVMNonHeap float64 `json:"max_jvm_non_heap"`
}

// TimeSeriesData contains the raw periodic samples collected during the run
type TimeSeriesData struct {
	Timestamps []time.Time `json:"timestamps"`
	CPUUsage   []float64   `json:"cpu_usage"`
	JVMHeap    []float64   `json:"jvm_heap"`
	JVMNonHeap []float64   `json:"jvm_non_heap"`
}
