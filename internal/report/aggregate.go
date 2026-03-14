package report

import (
	"sort"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/monitor"
	"github.com/keycloak-benchmark/keycloak-benchmark/pkg/types"
)

// Aggregate processes the raw latencies and monitor samples to produce a summary.
func Aggregate(duration time.Duration, requests, errors int64, latencies []time.Duration, samples []*monitor.Samples) types.Summary {
	summary := types.Summary{
		TotalRequests: requests,
		TotalErrors:   errors,
		Duration:      duration,
	}

	if duration > 0 {
		summary.RPS = float64(requests) / duration.Seconds()
	}

	if len(latencies) > 0 {
		// Calculate latencies
		var totalLatency time.Duration
		for _, l := range latencies {
			totalLatency += l
		}
		summary.LatencyAvg = totalLatency / time.Duration(len(latencies))

		// Sort to find percentiles and max
		sortedLatencies := make([]time.Duration, len(latencies))
		copy(sortedLatencies, latencies)
		sort.Slice(sortedLatencies, func(i, j int) bool { return sortedLatencies[i] < sortedLatencies[j] })

		p95Index := int(float64(len(sortedLatencies)) * 0.95)
		if p95Index >= len(sortedLatencies) {
			p95Index = len(sortedLatencies) - 1
		}
		summary.LatencyP95 = sortedLatencies[p95Index]

		p99Index := int(float64(len(sortedLatencies)) * 0.99)
		if p99Index >= len(sortedLatencies) {
			p99Index = len(sortedLatencies) - 1
		}
		summary.LatencyP99 = sortedLatencies[p99Index]

		summary.LatencyMax = sortedLatencies[len(sortedLatencies)-1]
	}

	if len(samples) > 0 {
		var totalCPU, totalHeap, totalNonHeap float64
		for _, s := range samples {
			totalCPU += s.CPUUsage
			if s.CPUUsage > summary.MaxCPUUsage {
				summary.MaxCPUUsage = s.CPUUsage
			}

			totalHeap += s.JVMHeap
			if s.JVMHeap > summary.MaxJVMHeap {
				summary.MaxJVMHeap = s.JVMHeap
			}

			totalNonHeap += s.JVMNonHeap
			if s.JVMNonHeap > summary.MaxJVMNonHeap {
				summary.MaxJVMNonHeap = s.JVMNonHeap
			}
		}

		count := float64(len(samples))
		summary.AvgCPUUsage = totalCPU / count
		summary.AvgJVMHeap = totalHeap / count
		summary.AvgJVMNonHeap = totalNonHeap / count
	}

	return summary
}
