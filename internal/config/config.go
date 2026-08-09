// Package config loads and validates FlowTest Local Agent configuration.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// DefaultConfigDir returns the default FlowTest agent configuration directory (~/.flowtest).
func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".flowtest"), nil
}

// DefaultConfigPath returns the default configuration file path (~/.flowtest/agent.yaml).
func DefaultConfigPath() (string, error) {
	dir, err := DefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "agent.yaml"), nil
}

// AgentConfig identifies the local agent instance.
type AgentConfig struct {
	Name string `mapstructure:"name"`
}

// CloudConfig describes how to reach the FlowTest Cloud ingestion gateway
// and control plane.
type CloudConfig struct {
	Endpoint      string `mapstructure:"endpoint"`
	EnrollmentURL string `mapstructure:"enrollmentUrl"`
}

// MockRuntimeConfig configures the local mock HTTP server.
type MockRuntimeConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Host    string `mapstructure:"host"`
	Port    int    `mapstructure:"port"`
}

// HealthConfig configures the local health/metrics HTTP server.
type HealthConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// ConnectionConfig manages the cloud gateway connection.
type ConnectionConfig struct {
	HeartbeatInterval time.Duration `mapstructure:"heartbeatInterval"`
	ReconnectMaxDelay time.Duration `mapstructure:"reconnectMaxDelay"`
	Insecure          bool          `mapstructure:"insecure"`
}

// ConcurrencyConfig defines backpressure and worker limits.
type ConcurrencyConfig struct {
	CloudMessages struct {
		Workers   int `mapstructure:"workers"`
		QueueSize int `mapstructure:"queueSize"`
	} `mapstructure:"cloudMessages"`
	Tests struct {
		MaxConcurrent int `mapstructure:"maxConcurrent"`
	} `mapstructure:"tests"`
	Assertions struct {
		MaxConcurrent int `mapstructure:"maxConcurrent"`
	} `mapstructure:"assertions"`
	ResultUpload struct {
		Workers   int `mapstructure:"workers"`
		QueueSize int `mapstructure:"queueSize"`
	} `mapstructure:"resultUpload"`
}

// RunnerConfig configures test execution.
type RunnerConfig struct {
	MaxConcurrentRuns int           `mapstructure:"maxConcurrentRuns"`
	DefaultTimeout    time.Duration `mapstructure:"defaultTimeout"`
}

// StorageConfig configures local persistence.
type StorageConfig struct {
	Path           string `mapstructure:"path"`
	MaxDiskUsageMb int    `mapstructure:"maxDiskUsageMb"`
}

// LoggingConfig configures structured logging.
type LoggingConfig struct {
	Level string `mapstructure:"level"`
}

type ProxyRoute struct {
	Name   string `yaml:"name"`
	Prefix string `yaml:"prefix"`
	Target string `yaml:"target"`
	Mode   string `yaml:"mode"`
}

// Config is the root FlowTest Local Agent configuration.
type Config struct {
	Agent       AgentConfig       `mapstructure:"agent"`
	Cloud       CloudConfig       `mapstructure:"cloud"`
	MockRuntime MockRuntimeConfig `mapstructure:"mockRuntime"`
	Health      HealthConfig      `mapstructure:"health"`
	Connection  ConnectionConfig  `mapstructure:"connection"`
	Runner      RunnerConfig      `mapstructure:"runner"`
	Concurrency ConcurrencyConfig `mapstructure:"concurrency"`
	Storage     StorageConfig     `mapstructure:"storage"`
	Logging     LoggingConfig     `mapstructure:"logging"`
	Proxy       []ProxyRoute      `mapstructure:"proxy"`

	// FilePath is the resolved path the configuration was loaded from.
	FilePath string `mapstructure:"-"`
}

// setDefaults populates viper with the documented default configuration values.
func setDefaults(v *viper.Viper) {
	v.SetDefault("agent.name", "local-agent")

	v.SetDefault("cloud.endpoint", "api.flowtest.dev:443")
	v.SetDefault("cloud.enrollmentUrl", "https://api.flowtest.dev/api/v1/agents/enroll")

	v.SetDefault("mockRuntime.enabled", true)
	v.SetDefault("mockRuntime.host", "127.0.0.1")
	v.SetDefault("mockRuntime.port", 9080)

	v.SetDefault("health.host", "127.0.0.1")
	v.SetDefault("health.port", 9081)

	v.SetDefault("connection.heartbeatInterval", 15*time.Second)
	v.SetDefault("connection.reconnectMaxDelay", 60*time.Second)

	v.SetDefault("runner.maxConcurrentRuns", 4)
	v.SetDefault("runner.defaultTimeout", 30*time.Second)

	v.SetDefault("concurrency.cloudMessages.workers", 16)
	v.SetDefault("concurrency.cloudMessages.queueSize", 500)
	v.SetDefault("concurrency.tests.maxConcurrent", 4)
	v.SetDefault("concurrency.assertions.maxConcurrent", 8)
	v.SetDefault("concurrency.resultUpload.workers", 8)
	v.SetDefault("concurrency.resultUpload.queueSize", 1000)

	v.SetDefault("storage.path", "~/.flowtest/data")
	v.SetDefault("storage.maxDiskUsageMb", 500)

	v.SetDefault("logging.level", "info")
}

// expandHome expands a leading "~" in path to the user's home directory.
func expandHome(path string) string {
	if path == "" || path[0] != '~' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return home
	}
	if len(path) > 1 && (path[1] == '/' || path[1] == filepath.Separator) {
		return filepath.Join(home, path[2:])
	}
	return path
}

// Load reads configuration from the given path (or the default location when
// empty), applying documented defaults for any unset fields.
func Load(path string) (*Config, error) {
	v := viper.New()
	setDefaults(v)

	resolvedPath := path
	if resolvedPath == "" {
		defaultPath, err := DefaultConfigPath()
		if err != nil {
			return nil, err
		}
		resolvedPath = defaultPath
	}

	v.SetConfigFile(resolvedPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok && !os.IsNotExist(err) {
			return nil, fmt.Errorf("read config %s: %w", resolvedPath, err)
		}
		// Missing config file is acceptable; defaults apply.
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	cfg.FilePath = resolvedPath
	cfg.Storage.Path = expandHome(cfg.Storage.Path)

	if err := Validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
