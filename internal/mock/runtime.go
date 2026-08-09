package mock

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
	"github.com/deeperlabs-tech/flowtest-agent/internal/proxy"
	"github.com/deeperlabs-tech/flowtest-agent/internal/security"
	"github.com/deeperlabs-tech/flowtest-agent/internal/telemetry"
)

// Runtime is the local HTTP server that serves mock responses.
type Runtime struct {
	cfg        *config.Config
	logger     *zap.Logger
	registry   *Registry
	scenarios  *ScenarioStore
	matcher    *Matcher
	templater  *DefaultTemplater
	httpServer *http.Server
}

// NewRuntime creates a new Mock Runtime HTTP server.
func NewRuntime(cfg *config.Config, logger *zap.Logger, registry *Registry) *Runtime {
	scenarios := NewScenarioStore()
	return &Runtime{
		cfg:       cfg,
		logger:    logger,
		registry:  registry,
		scenarios: scenarios,
		matcher:   &Matcher{Registry: registry, Scenarios: scenarios},
		templater: NewDefaultTemplater(),
	}
}

// Run starts the mock HTTP server and blocks until the context is cancelled.
func (rt *Runtime) Run(ctx context.Context) error {
	if !rt.cfg.MockRuntime.Enabled {
		rt.logger.Info("Mock runtime is disabled")
		return nil
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", rt.handleRequest)

	var handler http.Handler = mux

	if len(rt.cfg.Proxy) > 0 {
		var proxyRoutes []proxy.Route
		for _, pr := range rt.cfg.Proxy {
			proxyRoutes = append(proxyRoutes, proxy.Route{
				Name:   pr.Name,
				Prefix: pr.Prefix,
				Target: pr.Target,
				Mode:   proxy.Mode(pr.Mode),
			})
		}
		
		allowlist := security.NewAllowlist()
		// (In a real app, we'd also read allowlist overrides from config here)
		
		proxySrv := proxy.NewServer(rt.logger, proxyRoutes, mux, allowlist)
		handler = proxySrv
	}

	addr := net.JoinHostPort(rt.cfg.MockRuntime.Host, fmt.Sprintf("%d", rt.cfg.MockRuntime.Port))
	rt.httpServer = &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 3 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		rt.logger.Info("Starting Mock Runtime server", zap.String("addr", addr))
		if err := rt.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := rt.httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown mock runtime: %w", err)
		}
		return nil
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("mock runtime server error: %w", err)
		}
		return nil
	}
}

func (rt *Runtime) handleRequest(w http.ResponseWriter, req *http.Request) {
	telemetry.Inc(telemetry.MockRequestsTotal)
	def := rt.matcher.Match(req)
	if def == nil {
		telemetry.Inc(telemetry.MockMatchFailuresTotal)
		http.Error(w, "No matching mock found", http.StatusNotFound)
		return
	}

	rt.logger.Debug("Mock matched", zap.String("id", def.ID), zap.String("path", def.Path))

	// Milestone 10: State Transition
	if def.ScenarioName != "" && def.NewState != "" {
		rt.scenarios.SetState(def.ScenarioName, def.NewState)
		rt.logger.Debug("Scenario state updated", 
			zap.String("scenario", def.ScenarioName), 
			zap.String("newState", def.NewState))
	}

	// Milestone 9: Mock Response Templating
	body := rt.templater.Render(def.Response.Body)

	if def.Response.DelayMs > 0 {
		time.Sleep(time.Duration(def.Response.DelayMs) * time.Millisecond)
	}

	for k, v := range def.Response.Headers {
		w.Header().Set(k, rt.templater.Render(v))
	}
	w.WriteHeader(def.Response.StatusCode)
	if body != "" {
		_, _ = w.Write([]byte(body))
	}
}
