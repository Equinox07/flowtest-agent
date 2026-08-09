package health

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestServer_HealthAndReady(t *testing.T) {
	logger := zap.NewNop()
	srv := NewServer("127.0.0.1", 19083, logger, func() (bool, string) {
		return true, ""
	}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Run(ctx) }()

	// The server listens asynchronously; wait briefly for it to bind.
	time.Sleep(100 * time.Millisecond)

	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down in time")
	}
}

func TestServer_ReadyHandlerReportsNotReady(t *testing.T) {
	logger := zap.NewNop()
	srv := NewServer("127.0.0.1", 19082, logger, func() (bool, string) {
		return false, "waiting for cloud connection"
	}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Run(ctx) }()

	time.Sleep(150 * time.Millisecond)

	resp, err := http.Get("http://127.0.0.1:19082/ready")
	if err != nil {
		t.Fatalf("GET /ready: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusServiceUnavailable)
	}
}
