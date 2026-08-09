// Package health exposes the local health, readiness, and metrics HTTP
// endpoints, and the `doctor` diagnostic command.
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// ReadinessFunc reports whether the agent is ready to serve traffic.
type ReadinessFunc func() (ready bool, detail string)

// StatusFunc returns the current agent status struct.
type StatusFunc func() any

// Server serves GET /health, GET /ready, GET /status and GET /metrics on a loopback
// address, as required by the agent foundation milestone.
type Server struct {
	httpServer *http.Server
	logger     *zap.Logger
	isReady    ReadinessFunc
	statusFunc StatusFunc
}

// NewServer constructs a health Server bound to host:port. isReady may be
// nil, in which case /ready always reports ready.
func NewServer(host string, port int, logger *zap.Logger, isReady ReadinessFunc, statusFunc StatusFunc) *Server {
	if isReady == nil {
		isReady = func() (bool, string) { return true, "" }
	}
	s := &Server{logger: logger, isReady: isReady, statusFunc: statusFunc}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/ready", s.handleReady)
	if s.statusFunc != nil {
		mux.HandleFunc("/status", s.handleStatus)
	}
	mux.Handle("/metrics", promhttp.Handler())

	s.httpServer = &http.Server{
		Addr:              net.JoinHostPort(host, fmt.Sprintf("%d", port)),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

// Addr returns the address the server is configured to listen on.
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

// Run starts the health server and blocks until ctx is cancelled, then
// performs a graceful shutdown.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown health server: %w", err)
		}
		return nil
	case err := <-errCh:
		return err
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, _ *http.Request) {
	ready, detail := s.isReady()
	w.Header().Set("Content-Type", "application/json")
	if !ready {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "not_ready", "detail": detail})
		return
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	status := s.statusFunc()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(status)
}
