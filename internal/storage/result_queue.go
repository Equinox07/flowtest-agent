package storage

import (
	"encoding/binary"
	"fmt"

	"go.etcd.io/bbolt"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"

	agentv1 "github.com/deeperlabs-tech/flowtest-agent/internal/genproto/agent/v1"
)

// EnqueueResult stores a TestRunResult to be uploaded later.
func (d *Database) EnqueueResult(result *agentv1.TestRunResult) error {
	data, err := proto.Marshal(result)
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}

	return d.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(BucketQueuedResults)
		if b == nil {
			return fmt.Errorf("bucket %s not found", BucketQueuedResults)
		}

		// Generate sequential ID
		id, _ := b.NextSequence()
		key := make([]byte, 8)
		binary.BigEndian.PutUint64(key, id)

		return b.Put(key, data)
	})
}

// DequeueResults retrieves up to 'limit' pending results and removes them from the queue.
func (d *Database) DequeueResults(limit int) ([]*agentv1.TestRunResult, error) {
	var results []*agentv1.TestRunResult
	var keysToRemove [][]byte

	err := d.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(BucketQueuedResults)
		if b == nil {
			return fmt.Errorf("bucket %s not found", BucketQueuedResults)
		}

		c := b.Cursor()
		for k, v := c.First(); k != nil && len(results) < limit; k, v = c.Next() {
			var res agentv1.TestRunResult
			if err := proto.Unmarshal(v, &res); err != nil {
				d.logger.Warn("Failed to unmarshal queued result, skipping", zap.Error(err))
				// Still mark it for removal so it doesn't block the queue forever
				keysToRemove = append(keysToRemove, append([]byte(nil), k...))
				continue
			}
			
			results = append(results, &res)
			keysToRemove = append(keysToRemove, append([]byte(nil), k...))
		}

		// Delete the processed items from the bucket
		for _, k := range keysToRemove {
			if err := b.Delete(k); err != nil {
				return err
			}
		}

		return nil
	})

	return results, err
}

// CountQueuedResults returns the number of results waiting to be uploaded.
func (d *Database) CountQueuedResults() (int, error) {
	var count int
	err := d.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket(BucketQueuedResults)
		if b == nil {
			return nil
		}
		count = b.Stats().KeyN
		return nil
	})
	return count, err
}
