// Package enrollment implements the one-time-token enrollment flow that
// exchanges an operator-issued enrollment token for durable agent
// credentials, and persists those credentials securely on local disk.
package enrollment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/deeperlabs-tech/flowtest-agent/internal/apperrors"
)

// Request describes an enrollment attempt.
type Request struct {
	Token     string
	AgentName string
}

// Client exchanges an enrollment token for agent Credentials.
type Client interface {
	Enroll(ctx context.Context, req Request) (*Credentials, error)
}

// HTTPClient is a Client backed by the FlowTest Cloud control plane REST
// enrollment endpoint.
type HTTPClient struct {
	enrollmentURL string
	httpClient    *http.Client
}

// NewHTTPClient constructs an HTTPClient targeting enrollmentURL.
func NewHTTPClient(enrollmentURL string) *HTTPClient {
	return &HTTPClient{
		enrollmentURL: enrollmentURL,
		httpClient:    &http.Client{Timeout: 15 * time.Second},
	}
}

// requestBody is the wire format sent to the enrollment endpoint.
type requestBody struct {
	Token     string `json:"token"`
	AgentName string `json:"agentName"`
}

// errorBody is the wire format returned by the enrollment endpoint on
// failure.
type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Enroll performs the enrollment HTTP call and maps failures onto typed
// apperrors. It never logs or returns the enrollment token or any
// credential material in error messages.
func (c *HTTPClient) Enroll(ctx context.Context, req Request) (*Credentials, error) {
	if err := ValidateTokenFormat(req.Token); err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrUnauthenticated, err)
	}

	payload, err := json.Marshal(requestBody(req))
	if err != nil {
		return nil, fmt.Errorf("encode enrollment request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.enrollmentURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build enrollment request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperrors.ErrConnectionUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read enrollment response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, mapErrorResponse(resp.StatusCode, body)
	}

	var creds Credentials
	if err := json.Unmarshal(body, &creds); err != nil {
		return nil, fmt.Errorf("decode enrollment response: %w", err)
	}
	if creds.AgentID == "" || creds.Certificate == "" || creds.PrivateKey == "" || creds.CACertificate == "" || creds.GatewayEndpoint == "" {
		return nil, fmt.Errorf("enrollment response missing required fields")
	}
	return &creds, nil
}

// mapErrorResponse translates an HTTP error response into a typed
// apperrors sentinel, wrapped with the cloud-provided message when present.
func mapErrorResponse(statusCode int, body []byte) error {
	var parsed errorBody
	_ = json.Unmarshal(body, &parsed)

	detail := parsed.Message
	if detail == "" {
		detail = parsed.Error
	}

	var base error
	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		base = apperrors.ErrUnauthenticated
	case http.StatusGone:
		base = apperrors.ErrTokenExpired
	case http.StatusConflict:
		base = apperrors.ErrTokenAlreadyUsed
	default:
		base = fmt.Errorf("enrollment failed with status %d", statusCode)
	}

	if detail == "" {
		return base
	}
	return fmt.Errorf("%w: %s", base, detail)
}
