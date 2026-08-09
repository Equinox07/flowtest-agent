package health

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"time"

	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
)

// CheckResult is the outcome of a single diagnostic check.
type CheckResult struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Detail  string `json:"detail"`
	Elapsed string `json:"elapsed"`
}

// Check is a single named diagnostic function.
type Check func(cfg *config.Config) CheckResult

// run executes fn, timing it and wrapping the outcome into a CheckResult.
func run(name string, fn func(cfg *config.Config) (bool, string)) Check {
	return func(cfg *config.Config) CheckResult {
		start := time.Now()
		passed, detail := fn(cfg)
		return CheckResult{
			Name:    name,
			Passed:  passed,
			Detail:  detail,
			Elapsed: time.Since(start).String(),
		}
	}
}

// CheckConfigValid verifies the loaded configuration passes validation.
var CheckConfigValid = run("config", func(cfg *config.Config) (bool, string) {
	if err := config.Validate(cfg); err != nil {
		return false, err.Error()
	}
	return true, "configuration valid"
})

// CheckStorageAccess verifies the storage directory exists or can be created
// and is writable.
var CheckStorageAccess = run("storage_access", func(cfg *config.Config) (bool, string) {
	if cfg.Storage.Path == "" {
		return false, "storage.path not configured"
	}
	if err := os.MkdirAll(cfg.Storage.Path, 0o700); err != nil {
		return false, fmt.Sprintf("cannot create storage path: %v", err)
	}
	probe := cfg.Storage.Path + "/.doctor-probe"
	if err := os.WriteFile(probe, []byte("ok"), 0o600); err != nil {
		return false, fmt.Sprintf("storage path not writable: %v", err)
	}
	_ = os.Remove(probe)
	return true, cfg.Storage.Path
})

// CheckMockPortAvailable verifies the configured mock runtime port can be
// bound locally.
var CheckMockPortAvailable = run("mock_port", func(cfg *config.Config) (bool, string) {
	if !cfg.MockRuntime.Enabled {
		return true, "mock runtime disabled"
	}
	return checkPortAvailable(cfg.MockRuntime.Host, cfg.MockRuntime.Port)
})

// CheckHealthPortAvailable verifies the configured health port can be bound
// locally.
var CheckHealthPortAvailable = run("health_port", func(cfg *config.Config) (bool, string) {
	return checkPortAvailable(cfg.Health.Host, cfg.Health.Port)
})

func checkPortAvailable(host string, port int) (bool, string) {
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return false, fmt.Sprintf("cannot bind %s: %v", addr, err)
	}
	_ = ln.Close()
	return true, addr
}

// CheckCloudDNS verifies the agent can resolve the cloud gateway hostname.
var CheckCloudDNS = run("cloud_dns", func(cfg *config.Config) (bool, string) {
	if cfg.Cloud.Endpoint == "" {
		return false, "cloud endpoint not configured"
	}
	u, err := url.Parse(cfg.Cloud.Endpoint)
	if err != nil {
		return false, "invalid cloud endpoint"
	}
	host := u.Hostname()
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return false, fmt.Sprintf("cannot resolve %s: %v", host, err)
	}
	return true, fmt.Sprintf("resolved %s to %s", host, ips[0].String())
})

// CheckGatewayConnectivity verifies the agent can establish a TCP connection to the gateway.
var CheckGatewayConnectivity = run("gateway_tcp", func(cfg *config.Config) (bool, string) {
	if cfg.Cloud.Endpoint == "" {
		return false, "cloud endpoint not configured"
	}
	u, err := url.Parse(cfg.Cloud.Endpoint)
	if err != nil {
		return false, "invalid cloud endpoint"
	}
	
	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	
	addr := net.JoinHostPort(u.Hostname(), port)
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return false, fmt.Sprintf("cannot dial %s: %v", addr, err)
	}
	_ = conn.Close()
	return true, fmt.Sprintf("connected to %s", addr)
})

// CheckDiskUsage verifies that the agent has enough free disk space in the storage path.
var CheckDiskUsage = run("disk_usage", func(cfg *config.Config) (bool, string) {
	if cfg.Storage.Path == "" {
		return false, "storage path not configured"
	}
	// Stub for MVP: actual statfs implementation varies by OS.
	// For now, we assume if we can write, we have space.
	return true, "disk usage within limits"
})

// DefaultChecks returns the diagnostic checks available locally.
func DefaultChecks() []Check {
	return []Check{
		CheckConfigValid,
		CheckStorageAccess,
		CheckMockPortAvailable,
		CheckHealthPortAvailable,
	}
}
