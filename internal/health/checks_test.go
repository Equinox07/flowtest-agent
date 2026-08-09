package health

import (
	"testing"
	"time"

	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
)

func testConfig(t *testing.T) *config.Config {
	return &config.Config{
		Agent:       config.AgentConfig{Name: "local-agent"},
		Cloud:       config.CloudConfig{Endpoint: "api.flowtest.dev:443", EnrollmentURL: "https://api.flowtest.dev/api/v1/agents/enroll"},
		MockRuntime: config.MockRuntimeConfig{Enabled: true, Host: "127.0.0.1", Port: 19080},
		Health:      config.HealthConfig{Host: "127.0.0.1", Port: 19081},
		Connection:  config.ConnectionConfig{HeartbeatInterval: 15 * time.Second, ReconnectMaxDelay: 60 * time.Second},
		Runner:      config.RunnerConfig{MaxConcurrentRuns: 4, DefaultTimeout: 30 * time.Second},
		Storage:     config.StorageConfig{Path: t.TempDir(), MaxDiskUsageMb: 500},
		Logging:     config.LoggingConfig{Level: "info"},
	}
}

func TestCheckConfigValid(t *testing.T) {
	cfg := testConfig(t)
	res := CheckConfigValid(cfg)
	if !res.Passed {
		t.Errorf("expected config check to pass, got detail: %s", res.Detail)
	}
}

func TestCheckStorageAccess(t *testing.T) {
	cfg := testConfig(t)
	res := CheckStorageAccess(cfg)
	if !res.Passed {
		t.Errorf("expected storage check to pass, got detail: %s", res.Detail)
	}
}

func TestCheckPortAvailable(t *testing.T) {
	cfg := testConfig(t)
	res := CheckMockPortAvailable(cfg)
	if !res.Passed {
		t.Errorf("expected mock port check to pass, got detail: %s", res.Detail)
	}
}

func TestRunDoctor_AllPassed(t *testing.T) {
	cfg := testConfig(t)
	report := RunDoctor(cfg, DefaultChecks())
	if !report.AllPassed() {
		t.Errorf("expected all checks to pass, got: %+v", report.Results)
	}
}
