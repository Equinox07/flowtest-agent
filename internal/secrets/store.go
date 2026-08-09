package secrets

import (
	"sync"
)

// Store holds secrets in memory during agent runtime.
type Store struct {
	mu      sync.RWMutex
	secrets map[string]string
}

// NewStore initializes an empty in-memory secret store.
func NewStore() *Store {
	return &Store{
		secrets: make(map[string]string),
	}
}

// Set stores a secret value.
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.secrets[key] = value
}

// Get retrieves a secret value.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.secrets[key]
	return val, ok
}

// ListKeys returns all secret keys for masking purposes (does not return values).
func (s *Store) ListKeys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.secrets))
	for k := range s.secrets {
		keys = append(keys, k)
	}
	return keys
}

// ListValues returns all raw values for masking purposes.
// CARE: Keep this strictly within the Masker domain.
func (s *Store) ListValues() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	vals := make([]string, 0, len(s.secrets))
	for _, v := range s.secrets {
		vals = append(vals, v)
	}
	return vals
}
