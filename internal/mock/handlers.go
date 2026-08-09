package mock

import (
	"context"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	agentv1 "github.com/deeperlabs-tech/flowtest-agent/internal/genproto/agent/v1"
)

// DeployHandler processes DEPLOY_MOCKS commands.
type DeployHandler struct {
	logger   *zap.Logger
	registry *Registry
}

// NewDeployHandler creates a handler for DEPLOY_MOCKS.
func NewDeployHandler(logger *zap.Logger, registry *Registry) *DeployHandler {
	return &DeployHandler{
		logger:   logger,
		registry: registry,
	}
}

// Handle unmarshals mock definitions and deploys them.
func (h *DeployHandler) Handle(ctx context.Context, cmd *agentv1.Command) error {
	var definitions []Definition
	if err := json.Unmarshal(cmd.Payload, &definitions); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	if err := h.registry.DeployMocks(definitions); err != nil {
		return fmt.Errorf("deploy failed: %w", err)
	}

	h.logger.Info("Deployed mocks", zap.Int("count", len(definitions)))
	return nil
}

// RemoveHandler processes REMOVE_MOCKS commands.
type RemoveHandler struct {
	logger   *zap.Logger
	registry *Registry
}

// NewRemoveHandler creates a handler for REMOVE_MOCKS.
func NewRemoveHandler(logger *zap.Logger, registry *Registry) *RemoveHandler {
	return &RemoveHandler{
		logger:   logger,
		registry: registry,
	}
}

// Handle unmarshals mock IDs and removes them.
func (h *RemoveHandler) Handle(ctx context.Context, cmd *agentv1.Command) error {
	var ids []string
	if err := json.Unmarshal(cmd.Payload, &ids); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}

	if err := h.registry.RemoveMocks(ids); err != nil {
		return fmt.Errorf("remove failed: %w", err)
	}

	h.logger.Info("Removed mocks", zap.Int("count", len(ids)))
	return nil
}
