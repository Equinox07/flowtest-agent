package command

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	agentv1 "github.com/deeperlabs-tech/flowtest-agent/internal/genproto/agent/v1"
	"github.com/deeperlabs-tech/flowtest-agent/internal/storage"
	"github.com/deeperlabs-tech/flowtest-agent/internal/telemetry"
)

// Handler processes a specific type of cloud command.
type Handler interface {
	// Handle executes the command and returns an error if processing failed.
	// Returns a human-readable reason string on failure.
	Handle(ctx context.Context, cmd *agentv1.Command) error
}

// Processor receives commands from the StreamManager, routes them to the appropriate Handler,
// and manages command idempotency (added in M6).
type Processor struct {
	logger   *zap.Logger
	db       *storage.Database
	handlers map[string]Handler
}

// NewProcessor creates a new Command Processor.
func NewProcessor(logger *zap.Logger, db *storage.Database) *Processor {
	return &Processor{
		logger:   logger,
		db:       db,
		handlers: make(map[string]Handler),
	}
}

// Register maps a command type string to a specific Handler.
func (p *Processor) Register(cmdType string, handler Handler) {
	p.handlers[cmdType] = handler
}

// Process routes a cloud command to the appropriate handler.
// It returns a boolean indicating whether the command was accepted,
// and a reason string if it was rejected or failed.
func (p *Processor) Process(ctx context.Context, cmd *agentv1.Command) (bool, string) {
	if cmd == nil {
		return false, "empty command"
	}

	p.logger.Info("Received command", zap.String("id", cmd.CommandId), zap.String("type", cmd.Type))

	// Milestone 6: Check idempotency
	if p.db != nil && cmd.CommandId != "" {
		accepted, err := p.db.CheckAndMarkCommand(cmd.CommandId)
		if err != nil {
			p.logger.Error("Failed to check command idempotency", zap.Error(err))
			return false, "internal error checking command state"
		}
		if !accepted {
			p.logger.Info("Command already processed, skipping", zap.String("id", cmd.CommandId))
			// Returning true means "yes we handled it previously, so we're good".
			return true, "already processed"
		}
	}

	handler, exists := p.handlers[cmd.Type]
	if !exists {
		p.logger.Warn("Unknown command type", zap.String("type", cmd.Type))
		return false, fmt.Sprintf("unknown command type: %s", cmd.Type)
	}

	err := handler.Handle(ctx, cmd)
	if err != nil {
		p.logger.Error("Command execution failed", zap.String("id", cmd.CommandId), zap.Error(err))
		telemetry.Inc(telemetry.CommandsFailedTotal)
		return false, err.Error()
	}

	p.logger.Info("Command executed successfully", zap.String("id", cmd.CommandId))
	telemetry.Inc(telemetry.CommandsCompletedTotal)
	return true, ""
}
