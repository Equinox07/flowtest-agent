package enrollment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/deeperlabs-tech/flowtest-agent/internal/apperrors"
)

func TestHTTPClient_Enroll_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body requestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body.Token != "ft_enroll_valid" {
			t.Errorf("Token = %q, want ft_enroll_valid", body.Token)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Credentials{
			AgentID:         "agt_123",
			OrganizationID:  "org_123",
			ProjectID:       "prj_123",
			EnvironmentID:   "env_local",
			Certificate:     "cert",
			PrivateKey:      "key",
			CACertificate:   "ca",
			GatewayEndpoint: "gateway.flowtest.dev:443",
		})
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL)
	creds, err := client.Enroll(context.Background(), Request{Token: "ft_enroll_valid", AgentName: "test-agent"})
	if err != nil {
		t.Fatalf("Enroll() error = %v", err)
	}
	if creds.AgentID != "agt_123" {
		t.Errorf("AgentID = %q, want agt_123", creds.AgentID)
	}
}

func TestHTTPClient_Enroll_InvalidToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(errorBody{Error: "INVALID_TOKEN", Message: "token not recognized"})
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL)
	_, err := client.Enroll(context.Background(), Request{Token: "ft_enroll_bad", AgentName: "test-agent"})
	if !errors.Is(err, apperrors.ErrUnauthenticated) {
		t.Errorf("Enroll() error = %v, want ErrUnauthenticated", err)
	}
}

func TestHTTPClient_Enroll_ExpiredToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusGone)
		_ = json.NewEncoder(w).Encode(errorBody{Error: "TOKEN_EXPIRED", Message: "token expired"})
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL)
	_, err := client.Enroll(context.Background(), Request{Token: "ft_enroll_expired", AgentName: "test-agent"})
	if !errors.Is(err, apperrors.ErrTokenExpired) {
		t.Errorf("Enroll() error = %v, want ErrTokenExpired", err)
	}
}

func TestHTTPClient_Enroll_TokenAlreadyUsed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(errorBody{Error: "TOKEN_USED", Message: "token already redeemed"})
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL)
	_, err := client.Enroll(context.Background(), Request{Token: "ft_enroll_used", AgentName: "test-agent"})
	if !errors.Is(err, apperrors.ErrTokenAlreadyUsed) {
		t.Errorf("Enroll() error = %v, want ErrTokenAlreadyUsed", err)
	}
}

func TestHTTPClient_Enroll_RejectsMalformedTokenLocally(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	client := NewHTTPClient(srv.URL)
	_, err := client.Enroll(context.Background(), Request{Token: "not-a-token", AgentName: "test-agent"})
	if !errors.Is(err, apperrors.ErrUnauthenticated) {
		t.Errorf("Enroll() error = %v, want ErrUnauthenticated", err)
	}
	if called {
		t.Errorf("expected no network call for malformed token")
	}
}
