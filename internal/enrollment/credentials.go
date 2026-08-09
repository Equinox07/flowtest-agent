package enrollment

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/deeperlabs-tech/flowtest-agent/internal/apperrors"
	"github.com/deeperlabs-tech/flowtest-agent/internal/config"
)

// Credentials are the durable local agent identity issued by FlowTest Cloud
// upon successful enrollment. The enrollment token itself is never part of
// this structure and must never be persisted.
type Credentials struct {
	AgentID         string `json:"agentId"`
	OrganizationID  string `json:"organizationId"`
	ProjectID       string `json:"projectId"`
	EnvironmentID   string `json:"environmentId"`
	Certificate     string `json:"certificate"`
	PrivateKey      string `json:"privateKey"`
	CACertificate   string `json:"caCertificate"`
	GatewayEndpoint string `json:"gatewayEndpoint"`
}

// metadata is the on-disk representation of Credentials excluding key
// material, which is written to separate PEM files so it can be loaded
// directly as a tls.Certificate in later milestones.
type metadata struct {
	AgentID         string `json:"agentId"`
	OrganizationID  string `json:"organizationId"`
	ProjectID       string `json:"projectId"`
	EnvironmentID   string `json:"environmentId"`
	GatewayEndpoint string `json:"gatewayEndpoint"`
}

const (
	metadataFile = "agent.json"
	certFile     = "client.crt"
	keyFile      = "client.key"
	caFile       = "ca.crt"
)

// DefaultCredentialsDir returns the default directory used to persist agent
// credentials (~/.flowtest/credentials).
func DefaultCredentialsDir() (string, error) {
	dir, err := config.DefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "credentials"), nil
}

// Store persists and loads agent Credentials on local disk.
type Store interface {
	Save(creds Credentials) error
	Load() (*Credentials, error)
	Exists() bool
}

// FileStore is a Store backed by a directory containing an agent.json
// metadata file and PEM-encoded key material, each written with owner-only
// permissions.
type FileStore struct {
	dir string
}

// NewFileStore constructs a FileStore rooted at dir.
func NewFileStore(dir string) *FileStore {
	return &FileStore{dir: dir}
}

// Exists reports whether credentials have already been persisted.
func (s *FileStore) Exists() bool {
	_, err := os.Stat(filepath.Join(s.dir, metadataFile))
	return err == nil
}

// Save writes creds to disk. It never logs or echoes secret material.
func (s *FileStore) Save(creds Credentials) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("create credentials directory: %w", err)
	}

	meta := metadata{
		AgentID:         creds.AgentID,
		OrganizationID:  creds.OrganizationID,
		ProjectID:       creds.ProjectID,
		EnvironmentID:   creds.EnvironmentID,
		GatewayEndpoint: creds.GatewayEndpoint,
	}
	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("encode credential metadata: %w", err)
	}

	files := map[string][]byte{
		metadataFile: metaBytes,
		certFile:     []byte(creds.Certificate),
		keyFile:      []byte(creds.PrivateKey),
		caFile:       []byte(creds.CACertificate),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(s.dir, name), data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}

// Load reads previously persisted credentials from disk. It returns
// apperrors.ErrNotEnrolled if no credentials have been saved yet.
func (s *FileStore) Load() (*Credentials, error) {
	if !s.Exists() {
		return nil, apperrors.ErrNotEnrolled
	}

	metaBytes, err := os.ReadFile(filepath.Join(s.dir, metadataFile))
	if err != nil {
		return nil, fmt.Errorf("read credential metadata: %w", err)
	}
	var meta metadata
	if err := json.Unmarshal(metaBytes, &meta); err != nil {
		return nil, fmt.Errorf("decode credential metadata: %w", err)
	}

	cert, err := os.ReadFile(filepath.Join(s.dir, certFile))
	if err != nil {
		return nil, fmt.Errorf("read client certificate: %w", err)
	}
	key, err := os.ReadFile(filepath.Join(s.dir, keyFile))
	if err != nil {
		return nil, fmt.Errorf("read client key: %w", err)
	}
	ca, err := os.ReadFile(filepath.Join(s.dir, caFile))
	if err != nil {
		return nil, fmt.Errorf("read CA certificate: %w", err)
	}

	return &Credentials{
		AgentID:         meta.AgentID,
		OrganizationID:  meta.OrganizationID,
		ProjectID:       meta.ProjectID,
		EnvironmentID:   meta.EnvironmentID,
		GatewayEndpoint: meta.GatewayEndpoint,
		Certificate:     string(cert),
		PrivateKey:      string(key),
		CACertificate:   string(ca),
	}, nil
}
