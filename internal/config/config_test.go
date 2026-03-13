package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{
			name:    "valid default config",
			mutate:  func(c *Config) {},
			wantErr: "",
		},
		{
			name: "missing URL",
			mutate: func(c *Config) {
				c.KeycloakURL = ""
			},
			wantErr: "keycloak URL is required",
		},
		{
			name: "invalid URL",
			mutate: func(c *Config) {
				c.KeycloakURL = "://invalid-url"
			},
			wantErr: "invalid keycloak URL",
		},
		{
			name: "missing admin user",
			mutate: func(c *Config) {
				c.AdminUsername = ""
			},
			wantErr: "admin username is required",
		},
		{
			name: "missing admin password",
			mutate: func(c *Config) {
				c.AdminPassword = ""
			},
			wantErr: "admin password is required",
		},
		{
			name: "invalid load parameter",
			mutate: func(c *Config) {
				c.LoadParameter = 0
			},
			wantErr: "load parameter must be greater than 0",
		},
		{
			name: "invalid concurrency",
			mutate: func(c *Config) {
				c.Concurrency = 0
			},
			wantErr: "concurrency must be greater than 0",
		},
		{
			name: "too high concurrency",
			mutate: func(c *Config) {
				c.Concurrency = 1001
			},
			wantErr: "concurrency exceeds the maximum allowed value",
		},
		{
			name: "invalid request rate",
			mutate: func(c *Config) {
				c.RequestRate = 0
			},
			wantErr: "request rate must be greater than 0",
		},
		{
			name: "too high request rate",
			mutate: func(c *Config) {
				c.RequestRate = 10001
			},
			wantErr: "request rate exceeds the maximum allowed value",
		},
		{
			name: "invalid duration",
			mutate: func(c *Config) {
				c.Duration = 0
			},
			wantErr: "duration must be greater than 0",
		},
		{
			name: "too high duration",
			mutate: func(c *Config) {
				c.Duration = 2 * time.Hour
			},
			wantErr: "duration exceeds the maximum allowed value",
		},
		{
			name: "invalid ramp-up",
			mutate: func(c *Config) {
				c.RampUp = -1 * time.Second
			},
			wantErr: "ramp-up duration cannot be negative",
		},
		{
			name: "invalid ramp-down",
			mutate: func(c *Config) {
				c.RampDown = -1 * time.Second
			},
			wantErr: "ramp-down duration cannot be negative",
		},
		{
			name: "ramp up/down exceeds duration",
			mutate: func(c *Config) {
				c.Duration = 10 * time.Second
				c.RampUp = 6 * time.Second
				c.RampDown = 5 * time.Second
			},
			wantErr: "sum of ramp-up and ramp-down durations must be strictly less than total duration",
		},
		{
			name: "missing output file",
			mutate: func(c *Config) {
				c.OutputFile = ""
			},
			wantErr: "output file path is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewDefaultConfig()
			tt.mutate(cfg)
			err := cfg.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			}
		})
	}
}
