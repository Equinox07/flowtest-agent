package config

import (
	"testing"
	"time"
)

func validConfig() *Config {
	return &Config{
		Agent:       AgentConfig{Name: "local-agent"},
		Cloud:       CloudConfig{Endpoint: "api.flowtest.dev:443", EnrollmentURL: "https://api.flowtest.dev/api/v1/agents/enroll"},
		MockRuntime: MockRuntimeConfig{Enabled: true, Host: "127.0.0.1", Port: 9080},
		Health:      HealthConfig{Host: "127.0.0.1", Port: 9081},
		Connection:  ConnectionConfig{HeartbeatInterval: 15 * time.Second, ReconnectMaxDelay: 60 * time.Second},
		Runner:      RunnerConfig{MaxConcurrentRuns: 4, DefaultTimeout: 30 * time.Second},
		Storage:     StorageConfig{Path: "/tmp/flowtest", MaxDiskUsageMb: 500},
		Logging:     LoggingConfig{Level: "info"},
	}
}

func TestValidate_Valid(t *testing.T) {
	if err := Validate(validConfig()); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestValidate_InvalidCases(t *testing.T) {
	cases := map[string]func(*Config){
		"empty agent name":      func(c *Config) { c.Agent.Name = "" },
		"empty cloud endpoint":  func(c *Config) { c.Cloud.Endpoint = "" },
		"bad mock port":         func(c *Config) { c.MockRuntime.Port = 0 },
		"bad health port":       func(c *Config) { c.Health.Port = 70000 },
		"zero heartbeat":        func(c *Config) { c.Connection.HeartbeatInterval = 0 },
		"zero reconnect delay":  func(c *Config) { c.Connection.ReconnectMaxDelay = 0 },
		"zero max concurrent":   func(c *Config) { c.Runner.MaxConcurrentRuns = 0 },
		"zero default timeout":  func(c *Config) { c.Runner.DefaultTimeout = 0 },
		"empty storage path":    func(c *Config) { c.Storage.Path = "" },
		"zero max disk usage":   func(c *Config) { c.Storage.MaxDiskUsageMb = 0 },
		"invalid logging level": func(c *Config) { c.Logging.Level = "verbose" },
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			cfg := validConfig()
			mutate(cfg)
			if err := Validate(cfg); err == nil {
				t.Errorf("Validate() error = nil, want error for case %q", name)
			}
		})
	}
}
