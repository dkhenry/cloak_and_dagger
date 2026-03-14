package report

import (
	"testing"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/monitor"
	"github.com/stretchr/testify/assert"
)

func TestAggregate(t *testing.T) {
	duration := 10 * time.Second
	requests := int64(100)
	errors := int64(2)
	latencies := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond, // max
	}
	
	// Duplicate 40ms enough times to make it p95 and p99
	for i := 0; i < 95; i++ {
		latencies = append(latencies, 20*time.Millisecond)
	}

	samples := []*monitor.Samples{
		{
			Timestamp:  time.Now(),
			CPUUsage:   10.0,
			JVMHeap:    100.0,
			JVMNonHeap: 50.0,
		},
		{
			Timestamp:  time.Now(),
			CPUUsage:   20.0,
			JVMHeap:    200.0,
			JVMNonHeap: 100.0,
		},
	}

	summary := Aggregate(duration, requests, errors, latencies, samples)

	assert.Equal(t, int64(100), summary.TotalRequests)
	assert.Equal(t, int64(2), summary.TotalErrors)
	assert.Equal(t, 10.0, summary.RPS)
	
	assert.Equal(t, 50*time.Millisecond, summary.LatencyMax)
	assert.Equal(t, 20.0, summary.MaxCPUUsage)
	assert.Equal(t, 15.0, summary.AvgCPUUsage)
	assert.Equal(t, 200.0, summary.MaxJVMHeap)
	assert.Equal(t, 150.0, summary.AvgJVMHeap)
	assert.Equal(t, 100.0, summary.MaxJVMNonHeap)
	assert.Equal(t, 75.0, summary.AvgJVMNonHeap)
}
