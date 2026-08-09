package connection

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	agentv1 "github.com/deeperlabs-tech/flowtest-agent/internal/genproto/agent/v1"
	"github.com/deeperlabs-tech/flowtest-agent/internal/telemetry"
)

// CommandProcessor is responsible for handling inbound cloud commands.
type CommandProcessor interface {
	Process(ctx context.Context, cmd *agentv1.Command) (accepted bool, reason string)
}

// StreamManager handles the bidirectional streaming logic, reconnection, and
// the bounded goroutines for sending and receiving messages.
type StreamManager struct {
	client      *Client
	logger      *zap.Logger
	db          Database
	reconnector *Reconnector
	statusFunc  func() (uptime int64, activeMocks int32, activeTests int32, queuedRes int32)
	agentVer    string
	cmdProc     CommandProcessor
	
	sendChan    chan *agentv1.AgentMessage

	// Connected flag (1 if connected, 0 otherwise)
	connected int32
}

// Database interface to break cyclic dependency
type Database interface {
	EnqueueResult(result *agentv1.TestRunResult) error
	DequeueResults(limit int) ([]*agentv1.TestRunResult, error)
}

// NewStreamManager creates a new StreamManager.
func NewStreamManager(client *Client, logger *zap.Logger, db Database, agentVer string, statusFunc func() (int64, int32, int32, int32), cmdProc CommandProcessor) *StreamManager {
	return &StreamManager{
		client:      client,
		logger:      logger,
		db:          db,
		reconnector: NewReconnector(client.cfg.Connection.ReconnectMaxDelay),
		statusFunc:  statusFunc,
		agentVer:    agentVer,
		cmdProc:     cmdProc,
		sendChan:    make(chan *agentv1.AgentMessage, 100),
	}
}

// IsConnected returns true if the stream is currently established.
func (sm *StreamManager) IsConnected() bool {
	return atomic.LoadInt32(&sm.connected) == 1
}

// Run establishes the gRPC connection and maintains it, reconnecting on failure
// until the provided context is cancelled.
func (sm *StreamManager) Run(ctx context.Context) error {
	for {
		err := sm.connectAndServe(ctx)
		
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err() // Context cancelled, exit loop
			}
			sm.logger.Warn("Connection dropped, reconnecting...", zap.Error(err))
			telemetry.Inc(telemetry.AgentReconnectTotal)
		}

		// Wait before reconnecting
		if err := sm.reconnector.Wait(ctx); err != nil {
			return err
		}
	}
}

func (sm *StreamManager) connectAndServe(ctx context.Context) error {
	conn, err := sm.client.dial(ctx)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			sm.logger.Warn("Failed to close gRPC connection", zap.Error(err))
		}
	}()

	grpcClient := agentv1.NewAgentGatewayServiceClient(conn)
	
	stream, err := grpcClient.Connect(ctx)
	if err != nil {
		return fmt.Errorf("open stream: %w", err)
	}

	sm.reconnector.Reset()
	atomic.StoreInt32(&sm.connected, 1)
	defer atomic.StoreInt32(&sm.connected, 0)
	
	telemetry.Inc(telemetry.AgentConnected)
	sm.logger.Info("Connected to FlowTest Cloud")

	// Milestone 18: Offline Result Queue flush
	// Fire off a background goroutine to drain the queue up to the stream
	go sm.flushOfflineQueue(ctx)

	g, gCtx := errgroup.WithContext(ctx)

	// Send loop - will handle heartbeats and outbound messages
	g.Go(func() error {
		return sm.sendLoop(gCtx, stream)
	})

	// Receive loop
	g.Go(func() error {
		return sm.receiveLoop(gCtx, stream)
	})

	return g.Wait()
}

func (sm *StreamManager) sendLoop(ctx context.Context, stream agentv1.AgentGatewayService_ConnectClient) error {
	ticker := time.NewTicker(sm.client.cfg.Connection.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// Attempt to close the send direction of the stream gracefully
			_ = stream.CloseSend()
			return ctx.Err()
		case msg := <-sm.sendChan:
			if err := stream.Send(msg); err != nil {
				return fmt.Errorf("send message: %w", err)
			}
		case <-ticker.C:
			// Milestone 4: Heartbeats
			var uptime int64
			var activeMocks, activeTests, queuedRes int32
			
			if sm.statusFunc != nil {
				uptime, activeMocks, activeTests, queuedRes = sm.statusFunc()
				telemetry.SetGauges(int64(queuedRes), int64(activeTests), int64(activeMocks))
			}

			hb := &agentv1.AgentMessage{
				AgentId: sm.client.creds.AgentID,
				Payload: &agentv1.AgentMessage_Heartbeat{
					Heartbeat: &agentv1.Heartbeat{
						Version:        sm.agentVer,
						UptimeSeconds:  uptime,
						ActiveMocks:    activeMocks,
						ActiveTestRuns: activeTests,
						QueuedResults:  queuedRes,
					},
				},
			}
			if err := stream.Send(hb); err != nil {
				return fmt.Errorf("send heartbeat: %w", err)
			}
			telemetry.Inc(telemetry.HeartbeatTotal)
			sm.logger.Debug("Heartbeat sent", zap.Int64("uptime", uptime))
		}
	}
}

func (sm *StreamManager) receiveLoop(ctx context.Context, stream agentv1.AgentGatewayService_ConnectClient) error {
	for {
		msg, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				return fmt.Errorf("server closed stream: %w", err)
			}
			if status.Code(err) == codes.Canceled {
				return nil
			}
			return fmt.Errorf("receive error: %w", err)
		}

		// Milestone 5: Command processing
		if sm.cmdProc != nil {
			if cmd := msg.GetCommand(); cmd != nil {
				telemetry.Inc(telemetry.CommandsReceivedTotal)
				accepted, reason := sm.cmdProc.Process(ctx, cmd)
				
				ack := &agentv1.AgentMessage{
					AgentId: sm.client.creds.AgentID,
					Payload: &agentv1.AgentMessage_CommandAck{
						CommandAck: &agentv1.CommandAck{
							CommandId: cmd.CommandId,
							Accepted:  accepted,
							Reason:    reason,
						},
					},
				}
				
				// Send ack asynchronously to avoid blocking receive loop
				select {
				case sm.sendChan <- ack:
				default:
					sm.logger.Warn("Send channel full, dropping command ack", zap.String("command_id", cmd.CommandId))
				}
			}
		}

		sm.logger.Debug("Received message from cloud", zap.Any("message", msg))
	}
}

// SendTestRunUpdate pushes a test progress update to the cloud.
func (sm *StreamManager) SendTestRunUpdate(ctx context.Context, update *agentv1.TestRunUpdate) error {
	if update.Status == "RUNNING" {
		telemetry.Inc(telemetry.TestsStartedTotal)
	}

	msg := &agentv1.AgentMessage{
		AgentId: sm.client.creds.AgentID,
		Payload: &agentv1.AgentMessage_TestRunUpdate{
			TestRunUpdate: update,
		},
	}
	
	select {
	case sm.sendChan <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		sm.logger.Warn("Send channel full, dropping test update", zap.String("test_run_id", update.TestRunId))
		return fmt.Errorf("send channel full")
	}
}

func (sm *StreamManager) SendTestRunResult(ctx context.Context, result *agentv1.TestRunResult) error {
	telemetry.Inc(telemetry.TestsCompletedTotal)
	if result.Status == "FAILED" { // Or whatever the explicit fail enum is
		telemetry.Inc(telemetry.TestsFailedTotal)
	}

	msg := &agentv1.AgentMessage{
		AgentId: sm.client.creds.AgentID,
		Payload: &agentv1.AgentMessage_TestRunResult{
			TestRunResult: result,
		},
	}
	
	select {
	case sm.sendChan <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Milestone 18: Enqueue if disconnected/channel full
		sm.logger.Warn("Send channel full or offline, queueing result to disk", zap.String("test_run_id", result.TestRunId))
		if sm.db != nil {
			if err := sm.db.EnqueueResult(result); err != nil {
				sm.logger.Error("Failed to queue result offline", zap.Error(err))
				return err
			}
		}
		return nil
	}
}

// flushOfflineQueue dequeues stored results and attempts to push them over the channel.
func (sm *StreamManager) flushOfflineQueue(ctx context.Context) {
	if sm.db == nil {
		return
	}

	// Wait a moment for connection stability
	select {
	case <-time.After(2 * time.Second):
	case <-ctx.Done():
		return
	}

	for {
		results, err := sm.db.DequeueResults(50)
		if err != nil {
			sm.logger.Error("Failed to dequeue offline results", zap.Error(err))
			return
		}
		if len(results) == 0 {
			break // Empty
		}

		sm.logger.Info("Flushing offline results to cloud", zap.Int("count", len(results)))

		for _, res := range results {
			msg := &agentv1.AgentMessage{
				AgentId: sm.client.creds.AgentID,
				Payload: &agentv1.AgentMessage_TestRunResult{
					TestRunResult: res,
				},
			}

			select {
			case <-ctx.Done():
				return // Abort flush, remain in DB or dropped if dequeued
			case sm.sendChan <- msg:
				// Sent!
			}
		}
	}
}


