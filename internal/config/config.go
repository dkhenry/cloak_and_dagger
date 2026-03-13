package config

import (
	"errors"
	"fmt"
	"net/url"
	"time"
)

// Config represents the central configuration structure for the benchmarking tool.
type Config struct {
	// Connection Settings
	KeycloakURL   string
	MetricsURL    string
	AdminUsername string
	AdminPassword string

	// Workload Settings
	LoadParameter int
	Concurrency   int
	RequestRate   int
	Duration      time.Duration
	RampUp        time.Duration
	RampDown      time.Duration

	// Output Settings
	OutputFile string
}

// Validate checks if the configuration is valid and all required fields are present and within acceptable ranges.
func (c *Config) Validate() error {
	if c.KeycloakURL == "" {
		return errors.New("keycloak URL is required")
	}

	_, err := url.ParseRequestURI(c.KeycloakURL)
	if err != nil {
		return fmt.Errorf("invalid keycloak URL: %w", err)
	}

	if c.MetricsURL != "" {
		_, err := url.ParseRequestURI(c.MetricsURL)
		if err != nil {
			return fmt.Errorf("invalid metrics URL: %w", err)
		}
	}

	if c.AdminUsername == "" {
		return errors.New("admin username is required")
	}

	if c.AdminPassword == "" {
		return errors.New("admin password is required")
	}

	if c.LoadParameter <= 0 {
		return errors.New("load parameter must be greater than 0")
	}

	if c.Concurrency <= 0 {
		return errors.New("concurrency must be greater than 0")
	}
	if c.Concurrency > 1000 {
		return errors.New("concurrency exceeds the maximum allowed value of 1000")
	}

	if c.RequestRate <= 0 {
		return errors.New("request rate must be greater than 0")
	}
	if c.RequestRate > 10000 {
		return errors.New("request rate exceeds the maximum allowed value of 10000")
	}

	if c.Duration <= 0 {
		return errors.New("duration must be greater than 0")
	}
	if c.Duration > time.Hour {
		return errors.New("duration exceeds the maximum allowed value of 1 hour")
	}

	if c.RampUp < 0 {
		return errors.New("ramp-up duration cannot be negative")
	}

	if c.RampDown < 0 {
		return errors.New("ramp-down duration cannot be negative")
	}

	if c.RampUp+c.RampDown >= c.Duration {
		return errors.New("sum of ramp-up and ramp-down durations must be strictly less than total duration")
	}

	if c.OutputFile == "" {
		return errors.New("output file path is required")
	}

	return nil
}

// NewDefaultConfig returns a Config initialized with default values.
func NewDefaultConfig() *Config {
	return &Config{
		KeycloakURL:   "http://localhost:8080",
		MetricsURL:    "http://localhost:9000/metrics",
		AdminUsername: "admin",
		AdminPassword: "admin",
		LoadParameter: 10,
		Concurrency:   10,
		RequestRate:   100,
		Duration:      1 * time.Minute,
		RampUp:        10 * time.Second,
		RampDown:      10 * time.Second,
		OutputFile:    "benchmark-result.json",
	}
}
