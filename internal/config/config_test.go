package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad_DefaultsWhenFileMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Agent.Name != "local-agent" {
		t.Errorf("Agent.Name = %q, want local-agent", cfg.Agent.Name)
	}
	if cfg.Cloud.Endpoint != "api.flowtest.dev:443" {
		t.Errorf("Cloud.Endpoint = %q", cfg.Cloud.Endpoint)
	}
	if cfg.MockRuntime.Port != 9080 {
		t.Errorf("MockRuntime.Port = %d, want 9080", cfg.MockRuntime.Port)
	}
	if cfg.Health.Port != 9081 {
		t.Errorf("Health.Port = %d, want 9081", cfg.Health.Port)
	}
	if cfg.Connection.HeartbeatInterval != 15*time.Second {
		t.Errorf("Connection.HeartbeatInterval = %v, want 15s", cfg.Connection.HeartbeatInterval)
	}
	if cfg.Runner.MaxConcurrentRuns != 4 {
		t.Errorf("Runner.MaxConcurrentRuns = %d, want 4", cfg.Runner.MaxConcurrentRuns)
	}
}

func TestLoad_ReadsYamlOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agent.yaml")
	content := []byte("agent:\n  name: custom-agent\nmockRuntime:\n  port: 9999\nlogging:\n  level: debug\n")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Agent.Name != "custom-agent" {
		t.Errorf("Agent.Name = %q, want custom-agent", cfg.Agent.Name)
	}
	if cfg.MockRuntime.Port != 9999 {
		t.Errorf("MockRuntime.Port = %d, want 9999", cfg.MockRuntime.Port)
	}
	if cfg.Logging.Level != "debug" {
		t.Errorf("Logging.Level = %q, want debug", cfg.Logging.Level)
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory available")
	}
	got := expandHome("~/.flowtest/data")
	want := filepath.Join(home, ".flowtest/data")
	if got != want {
		t.Errorf("expandHome() = %q, want %q", got, want)
	}
}
