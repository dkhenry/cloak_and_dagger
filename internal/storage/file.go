package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/keycloak-benchmark/keycloak-benchmark/pkg/types"
)

const CurrentSchemaVersion = "1.0.0"

// Save writes the benchmark result to a file in JSON format.
func Save(filePath string, result *types.BenchmarkResult) error {
	result.SchemaVersion = CurrentSchemaVersion

	// Ensure the directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory for result file: %w", err)
	}

	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal benchmark result: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write result file: %w", err)
	}

	return nil
}

// Load reads the benchmark result from a file.
func Load(filePath string) (*types.BenchmarkResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read result file: %w", err)
	}

	var result types.BenchmarkResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal benchmark result: %w", err)
	}

	if result.SchemaVersion == "" {
		return nil, fmt.Errorf("invalid result file: missing schema version")
	}

	if result.SchemaVersion != CurrentSchemaVersion {
		return nil, fmt.Errorf("unsupported schema version: expected %s, got %s", CurrentSchemaVersion, result.SchemaVersion)
	}

	return &result, nil
}
