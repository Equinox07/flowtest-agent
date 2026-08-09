package enrollment

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/deeperlabs-tech/flowtest-agent/internal/apperrors"
)

func sampleCredentials() Credentials {
	return Credentials{
		AgentID:         "agt_123",
		OrganizationID:  "org_123",
		ProjectID:       "prj_123",
		EnvironmentID:   "env_local",
		Certificate:     "-----BEGIN CERTIFICATE-----\nfake\n-----END CERTIFICATE-----\n",
		PrivateKey:      "-----BEGIN PRIVATE KEY-----\nfake\n-----END PRIVATE KEY-----\n",
		CACertificate:   "-----BEGIN CERTIFICATE-----\nfakeca\n-----END CERTIFICATE-----\n",
		GatewayEndpoint: "gateway.flowtest.dev:443",
	}
}

func TestFileStore_SaveAndLoadRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "credentials")
	store := NewFileStore(dir)

	if store.Exists() {
		t.Fatalf("Exists() = true before Save()")
	}

	want := sampleCredentials()
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if !store.Exists() {
		t.Fatalf("Exists() = false after Save()")
	}

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if *got != want {
		t.Errorf("Load() = %+v, want %+v", *got, want)
	}
}

func TestFileStore_Load_NotEnrolled(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "credentials")
	store := NewFileStore(dir)

	_, err := store.Load()
	if !errors.Is(err, apperrors.ErrNotEnrolled) {
		t.Errorf("Load() error = %v, want ErrNotEnrolled", err)
	}
}

func TestFileStore_Save_RestrictsPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "credentials")
	store := NewFileStore(dir)

	if err := store.Save(sampleCredentials()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	for _, name := range []string{metadataFile, certFile, keyFile, caFile} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("%s permissions = %v, want 0600", name, perm)
		}
	}
}
