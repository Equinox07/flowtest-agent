package storage

import (
	"fmt"
	"path/filepath"
	"time"

	"go.etcd.io/bbolt"
	"go.uber.org/zap"
)

var (
	BucketMetadata         = []byte("metadata")
	BucketProcessedCmds    = []byte("processed_commands")
	BucketMockSnapshots    = []byte("mock_snapshots")
	BucketQueuedResults    = []byte("queued_results")
)

var defaultBuckets = [][]byte{
	BucketMetadata,
	BucketProcessedCmds,
	BucketMockSnapshots,
	BucketQueuedResults,
}

// Database represents the local BoltDB instance.
type Database struct {
	db     *bbolt.DB
	logger *zap.Logger
}

// Open initializes and opens the local database at the specified directory.
func Open(dir string, logger *zap.Logger) (*Database, error) {
	dbPath := filepath.Join(dir, "agent.db")
	
	// Timeout prevents agent from locking up if another process holds the DB
	options := &bbolt.Options{Timeout: 1 * time.Second}
	db, err := bbolt.Open(dbPath, 0600, options)
	if err != nil {
		return nil, fmt.Errorf("open boltdb %s: %w", dbPath, err)
	}

	// Ensure all standard buckets exist
	err = db.Update(func(tx *bbolt.Tx) error {
		for _, b := range defaultBuckets {
			if _, err := tx.CreateBucketIfNotExists(b); err != nil {
				return fmt.Errorf("create bucket %s: %w", b, err)
			}
		}
		return nil
	})
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	return &Database{
		db:     db,
		logger: logger,
	}, nil
}

// Close gracefully shuts down the database.
func (d *Database) Close() error {
	return d.db.Close()
}

// CheckAndMarkCommand idempotently checks if a command was already processed.
// If not processed, it marks it as processed and returns true (accepted).
// If already processed, it returns false.
func (d *Database) CheckAndMarkCommand(cmdID string) (bool, error) {
	var accepted bool
	
	err := d.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(BucketProcessedCmds)
		if b == nil {
			return fmt.Errorf("bucket %s not found", BucketProcessedCmds)
		}
		
		val := b.Get([]byte(cmdID))
		if val != nil {
			// Already processed
			accepted = false
			return nil
		}
		
		// Mark as processed with the current timestamp
		ts := time.Now().UTC().Format(time.RFC3339)
		if err := b.Put([]byte(cmdID), []byte(ts)); err != nil {
			return err
		}
		
		accepted = true
		return nil
	})
	
	if err != nil {
		return false, err
	}
	
	return accepted, nil
}

// DB returns the underlying bbolt.DB for subsystems that need direct access.
func (d *Database) DB() *bbolt.DB {
	return d.db
}
