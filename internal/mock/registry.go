package mock

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.etcd.io/bbolt"
	"go.uber.org/zap"

	"github.com/deeperlabs-tech/flowtest-agent/internal/storage"
)

// Definition represents a mock behavior to simulate.
type Definition struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Method        string            `json:"method"`
	Path          string            `json:"path"`
	Headers       map[string]string `json:"headers"`
	Body          string            `json:"body"`
	Response      Response          `json:"response"`
	ScenarioName  string            `json:"scenarioName,omitempty"`
	RequiredState string            `json:"requiredState,omitempty"`
	NewState      string            `json:"newState,omitempty"`
	UpdatedAt     time.Time         `json:"updatedAt"`
}

// Response defines the mock HTTP response.
type Response struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	DelayMs    int               `json:"delayMs"`
}

// Registry manages the current active mocks in memory, synchronized with the local database.
type Registry struct {
	mu     sync.RWMutex
	mocks  map[string]Definition
	db     *storage.Database
	logger *zap.Logger
}

// NewRegistry creates a mock registry and loads existing mocks from local storage.
func NewRegistry(db *storage.Database, logger *zap.Logger) *Registry {
	r := &Registry{
		mocks:  make(map[string]Definition),
		db:     db,
		logger: logger,
	}
	r.loadFromStorage()
	return r
}

func (r *Registry) loadFromStorage() {
	if r.db == nil {
		return
	}
	
	err := r.db.DB().View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(storage.BucketMockSnapshots)
		if b == nil {
			return nil
		}
		
		return b.ForEach(func(k, v []byte) error {
			var def Definition
			if err := json.Unmarshal(v, &def); err == nil {
				r.mocks[string(k)] = def
			}
			return nil
		})
	})
	
	if err != nil {
		r.logger.Error("Failed to load mock snapshots from storage", zap.Error(err))
	} else {
		r.logger.Info("Loaded mock snapshots from storage", zap.Int("count", len(r.mocks)))
	}
}

// DeployMocks atomically replaces or adds mocks to the registry and database.
func (r *Registry) DeployMocks(definitions []Definition) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.db != nil {
		err := r.db.DB().Update(func(tx *bbolt.Tx) error {
			b := tx.Bucket(storage.BucketMockSnapshots)
			if b == nil {
				return fmt.Errorf("bucket not found")
			}
			
			for _, def := range definitions {
				data, err := json.Marshal(def)
				if err != nil {
					return err
				}
				if err := b.Put([]byte(def.ID), data); err != nil {
					return err
				}
			}
			return nil
		})
		
		if err != nil {
			return fmt.Errorf("storage update: %w", err)
		}
	}
	
	for _, def := range definitions {
		r.mocks[def.ID] = def
	}
	
	return nil
}

// RemoveMocks removes specific mocks by ID from the registry and database.
func (r *Registry) RemoveMocks(ids []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if r.db != nil {
		err := r.db.DB().Update(func(tx *bbolt.Tx) error {
			b := tx.Bucket(storage.BucketMockSnapshots)
			if b == nil {
				return fmt.Errorf("bucket not found")
			}
			
			for _, id := range ids {
				if err := b.Delete([]byte(id)); err != nil {
					return err
				}
			}
			return nil
		})
		
		if err != nil {
			return fmt.Errorf("storage update: %w", err)
		}
	}
	
	for _, id := range ids {
		delete(r.mocks, id)
	}
	
	return nil
}

// GetAll returns a copy of all active mocks.
func (r *Registry) GetAll() []Definition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	res := make([]Definition, 0, len(r.mocks))
	for _, m := range r.mocks {
		res = append(res, m)
	}
	return res
}

// Count returns the number of active mocks.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.mocks)
}
