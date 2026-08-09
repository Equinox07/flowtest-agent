package connection

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
	"github.com/deeperlabs-tech/flowtest-agent/internal/enrollment"
)

// Client manages the long-lived bidirectional gRPC connection to the
// FlowTest Cloud ingestion gateway.
type Client struct {
	cfg    *config.Config
	logger *zap.Logger
	creds  *enrollment.Credentials
}

// NewClient constructs a new Client using the provided configuration, logger,
// and agent credentials.
func NewClient(cfg *config.Config, logger *zap.Logger, creds *enrollment.Credentials) *Client {
	return &Client{
		cfg:    cfg,
		logger: logger,
		creds:  creds,
	}
}

// createTLSCredentials builds the mTLS configuration required to authenticate
// with the ingestion gateway.
func (c *Client) createTLSCredentials() (credentials.TransportCredentials, error) {
	cert, err := tls.X509KeyPair([]byte(c.creds.Certificate), []byte(c.creds.PrivateKey))
	if err != nil {
		return nil, fmt.Errorf("load client key pair: %w", err)
	}

	caPool := x509.NewCertPool()
	if ok := caPool.AppendCertsFromPEM([]byte(c.creds.CACertificate)); !ok {
		return nil, fmt.Errorf("failed to append CA certificate")
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caPool,
		MinVersion:   tls.VersionTLS13,
	}

	return credentials.NewTLS(tlsConfig), nil
}

// dial establishes the gRPC connection to the gateway endpoint.
func (c *Client) dial(ctx context.Context) (*grpc.ClientConn, error) {
	var dialOptions []grpc.DialOption

	if c.cfg.Connection.Insecure {
		dialOptions = append(dialOptions, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else {
		tlsCreds, err := c.createTLSCredentials()
		if err != nil {
			return nil, fmt.Errorf("tls credentials: %w", err)
		}
		dialOptions = append(dialOptions, grpc.WithTransportCredentials(tlsCreds))
	}

	dialOptions = append(dialOptions, grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(5*1024*1024)))

	// Create a timeout context for the initial dial
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// NewClient replaces Dial and DialContext
	conn, err := grpc.NewClient(c.creds.GatewayEndpoint, dialOptions...)
	if err != nil {
		return nil, fmt.Errorf("dial gateway: %w", err)
	}

	// We may want to wait for the connection to be ready since WithBlock is deprecated.
	// For now, returning the connection is enough as RPCs will block or fail quickly.
	_ = dialCtx // keep context in scope if we add blocking logic later

	return conn, nil
}
