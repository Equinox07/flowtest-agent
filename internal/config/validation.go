package config

import (
	"errors"
	"fmt"
)

// Validate checks that a Config's values are usable, returning a descriptive
// error that never leaks secrets.
func Validate(cfg *Config) error {
	if cfg == nil {
		return errors.New("config: nil configuration")
	}

	var errs []error

	if cfg.Agent.Name == "" {
		errs = append(errs, errors.New("agent.name must not be empty"))
	}

	if cfg.Cloud.Endpoint == "" {
		errs = append(errs, errors.New("cloud.endpoint must not be empty"))
	}
	if cfg.Cloud.EnrollmentURL == "" {
		errs = append(errs, errors.New("cloud.enrollmentUrl must not be empty"))
	}

	if cfg.MockRuntime.Enabled {
		if cfg.MockRuntime.Port <= 0 || cfg.MockRuntime.Port > 65535 {
			errs = append(errs, fmt.Errorf("mockRuntime.port must be between 1 and 65535, got %d", cfg.MockRuntime.Port))
		}
		if cfg.MockRuntime.Host == "" {
			errs = append(errs, errors.New("mockRuntime.host must not be empty"))
		}
	}

	if cfg.Health.Port <= 0 || cfg.Health.Port > 65535 {
		errs = append(errs, fmt.Errorf("health.port must be between 1 and 65535, got %d", cfg.Health.Port))
	}
	if cfg.Health.Host == "" {
		errs = append(errs, errors.New("health.host must not be empty"))
	}

	if cfg.Connection.HeartbeatInterval <= 0 {
		errs = append(errs, errors.New("connection.heartbeatInterval must be positive"))
	}
	if cfg.Connection.ReconnectMaxDelay <= 0 {
		errs = append(errs, errors.New("connection.reconnectMaxDelay must be positive"))
	}

	if cfg.Runner.MaxConcurrentRuns <= 0 {
		errs = append(errs, errors.New("runner.maxConcurrentRuns must be positive"))
	}
	if cfg.Runner.DefaultTimeout <= 0 {
		errs = append(errs, errors.New("runner.defaultTimeout must be positive"))
	}

	if cfg.Storage.Path == "" {
		errs = append(errs, errors.New("storage.path must not be empty"))
	}
	if cfg.Storage.MaxDiskUsageMb <= 0 {
		errs = append(errs, errors.New("storage.maxDiskUsageMb must be positive"))
	}

	switch cfg.Logging.Level {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("logging.level must be one of debug|info|warn|error, got %q", cfg.Logging.Level))
	}

	if len(errs) > 0 {
		return fmt.Errorf("invalid configuration: %w", errors.Join(errs...))
	}
	return nil
}
