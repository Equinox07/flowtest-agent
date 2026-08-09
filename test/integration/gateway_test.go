package integration

import (
	"context"
	"net"
	"testing"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/deeperlabs-tech/flowtest-agent/internal/agent"
	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
	"github.com/deeperlabs-tech/flowtest-agent/internal/enrollment"
	agentv1 "github.com/deeperlabs-tech/flowtest-agent/internal/genproto/agent/v1"
)

// FakeCloud is an in-memory gRPC server simulating the FlowTest Cloud gateway.
type FakeCloud struct {
	agentv1.UnimplementedAgentGatewayServiceServer
	
	Connected chan struct{}
	Messages  chan *agentv1.AgentMessage
	Commands  chan *agentv1.CloudMessage
}

func NewFakeCloud() *FakeCloud {
	return &FakeCloud{
		Connected: make(chan struct{}),
		Messages:  make(chan *agentv1.AgentMessage, 100),
		Commands:  make(chan *agentv1.CloudMessage, 100),
	}
}

func (f *FakeCloud) Connect(stream grpc.BidiStreamingServer[agentv1.AgentMessage, agentv1.CloudMessage]) error {
	close(f.Connected)

	// Send commands loop
	go func() {
		for cmd := range f.Commands {
			_ = stream.Send(cmd)
		}
	}()

	// Receive loop
	for {
		msg, err := stream.Recv()
		if err != nil {
			return err
		}
		f.Messages <- msg
	}
}

func TestIntegrationScenarios(t *testing.T) {
	// 1. Setup Fake Cloud
	fakeCloud := NewFakeCloud()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	
	grpcServer := grpc.NewServer()
	agentv1.RegisterAgentGatewayServiceServer(grpcServer, fakeCloud)
	
	go func() {
		_ = grpcServer.Serve(lis)
	}()
	defer grpcServer.Stop()

	// 2. Setup Agent Config
	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	cfg.Agent.Name = "test-agent"
	cfg.Cloud.Endpoint = lis.Addr().String()
	cfg.MockRuntime.Enabled = true
	cfg.MockRuntime.Port = 9090 // use different port for test
	cfg.Health.Port = 9091
	cfg.Connection.HeartbeatInterval = 100 * time.Millisecond

	// Create temporary store for credentials to bypass enrollment checks for testing connection
	credsDir := t.TempDir()
	store := enrollment.NewFileStore(credsDir)
	creds := enrollment.Credentials{
		AgentID:         "test-agent-id",
		OrganizationID:  "test-org",
		ProjectID:       "test-project",
		EnvironmentID:   "test-env",
		GatewayEndpoint: lis.Addr().String(),
	}
	err = store.Save(creds)
	if err != nil {
		t.Fatalf("failed to save creds: %v", err)
	}
	
	// We must change directory so that the default storage path relative to home works, or we set it explicitly
	cfg.Storage.Path = credsDir
	cfg.Connection.Insecure = true
	
	logger, _ := zap.NewDevelopment()
	rt := agent.NewRuntime(cfg, logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	go func() {
		_ = rt.Run(ctx)
	}()

	// Scenario 2: Agent connects
	select {
	case <-fakeCloud.Connected:
		t.Log("Scenario 2: Agent connected")
	case <-time.After(5 * time.Second):
		t.Fatal("Agent did not connect")
	}

	// Scenario 3: Heartbeat sent
	select {
	case msg := <-fakeCloud.Messages:
		if hb := msg.GetHeartbeat(); hb != nil {
			t.Log("Scenario 3: Heartbeat sent", hb.Version)
		} else {
			t.Fatal("Expected heartbeat, got", msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Agent did not send heartbeat")
	}
	
	t.Log("Basic integration scenarios complete")
}
