// Package agent wires together the FlowTest Local Agent's top-level
// lifecycle: configuration, logging, and the local health server. Cloud
// connectivity, command processing, mocks, and test execution are added in
// later milestones.
package agent

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"github.com/deeperlabs-tech/flowtest-agent/internal/command"
	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
	"github.com/deeperlabs-tech/flowtest-agent/internal/connection"
	"github.com/deeperlabs-tech/flowtest-agent/internal/enrollment"
	"github.com/deeperlabs-tech/flowtest-agent/internal/health"
	"github.com/deeperlabs-tech/flowtest-agent/internal/mock"
	"github.com/deeperlabs-tech/flowtest-agent/internal/storage"
)

// Version is the agent build version, set via -ldflags at build time.
var Version = "dev"

// Runtime owns the top-level goroutines of a running agent process.
type Runtime struct {
	cfg          *config.Config
	logger       *zap.Logger
	db           *storage.Database
	healthSrv    *health.Server
	streamMgr    *connection.StreamManager
	mockRegistry *mock.Registry
	startedAt    time.Time
}

// NewRuntime constructs a Runtime from the given configuration and logger.
func NewRuntime(cfg *config.Config, logger *zap.Logger) *Runtime {
	rt := &Runtime{
		cfg:    cfg,
		logger: logger,
	}
	
	// Create health server first but pass getStatus function
	rt.healthSrv = health.NewServer(cfg.Health.Host, cfg.Health.Port, logger, rt.isReady, func() any { return rt.Status() })

	// Open the local database
	dbDir := cfg.Storage.Path
	if dbDir == "" {
		storeDir, err := enrollment.DefaultCredentialsDir()
		if err == nil {
			dbDir = storeDir
		} else {
			dbDir = "."
		}
	}
	
	db, err := storage.Open(dbDir, logger)
	if err != nil {
		logger.Fatal("Failed to open local database", zap.Error(err))
	}
	rt.db = db

	// Try to load credentials; if they exist, initialize StreamManager
	store := enrollment.NewFileStore(dbDir)
	if creds, err := store.Load(); err == nil {
		client := connection.NewClient(cfg, logger, creds)
			
			// Initialize Mock Registry
			rt.mockRegistry = mock.NewRegistry(db, logger)
			
			statusFn := func() (int64, int32, int32, int32) {
				s := rt.Status()
				//nolint:gosec
				return s.UptimeSeconds, int32(rt.mockRegistry.Count()), int32(s.ActiveTestRuns), int32(s.QueuedResults)
			}
			
			cmdProc := command.NewProcessor(logger, db)
			
			// Register mock handlers
			cmdProc.Register("DEPLOY_MOCKS", mock.NewDeployHandler(logger, rt.mockRegistry))
			cmdProc.Register("REMOVE_MOCKS", mock.NewRemoveHandler(logger, rt.mockRegistry))
			
		rt.streamMgr = connection.NewStreamManager(client, logger, db, Version, statusFn, cmdProc)
	}

	return rt
}

// isReady reports whether the agent is ready to serve local traffic. Cloud
// connectivity readiness is added in later milestones.
func (r *Runtime) isReady() (bool, string) {
	return true, ""
}

// Run starts all agent subsystems and blocks until ctx is cancelled, at
// which point every goroutine is given a bounded window to shut down
// gracefully.
func (r *Runtime) Run(ctx context.Context) error {
	r.startedAt = time.Now()
	r.logger.Info("starting flowtest-agent",
		zap.String("version", Version),
		zap.String("agentName", r.cfg.Agent.Name),
		zap.String("healthAddr", r.healthSrv.Addr()),
	)
	
	if r.db != nil {
		defer func() {
			if err := r.db.Close(); err != nil {
				r.logger.Error("Failed to close local database", zap.Error(err))
			}
		}()
	}

	g, gCtx := errgroup.WithContext(ctx)
	
	// Start Health Server
	g.Go(func() error {
		if err := r.healthSrv.Run(gCtx); err != nil {
			return fmt.Errorf("health server: %w", err)
		}
		return nil
	})

	// Start Cloud Connection if enrolled
	if r.streamMgr != nil {
		g.Go(func() error {
			if err := r.streamMgr.Run(gCtx); err != nil {
				return fmt.Errorf("stream manager: %w", err)
			}
			return nil
		})
	} else {
		r.logger.Warn("Agent is not enrolled. Start agent with 'connect' to connect to cloud.")
	}

	// Start Mock Runtime
	if r.cfg.MockRuntime.Enabled {
		mockRt := mock.NewRuntime(r.cfg, r.logger, r.mockRegistry) // Need to store mockRegistry in Runtime struct
		g.Go(func() error {
			if err := mockRt.Run(gCtx); err != nil {
				return fmt.Errorf("mock runtime: %w", err)
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}
	r.logger.Info("flowtest-agent stopped")
	return nil
}

// Status returns a snapshot of current agent health.
func (r *Runtime) Status() Status {
	connected := false
	if r.streamMgr != nil {
		connected = r.streamMgr.IsConnected()
	}

	return Status{
		Version:       Version,
		UptimeSeconds: int64(time.Since(r.startedAt).Seconds()),
		Connected:     connected,
		MockRuntimeUp: r.cfg.MockRuntime.Enabled,
	}
}
