package connection

import (
	"context"
	crand "crypto/rand"
	"math/big"
	"time"
)

// Reconnector manages the connection backoff strategy with jitter.
type Reconnector struct {
	maxDelay time.Duration
	attempts int
}

// NewReconnector creates a new Reconnector with the specified maximum delay.
func NewReconnector(maxDelay time.Duration) *Reconnector {
	if maxDelay == 0 {
		maxDelay = 60 * time.Second
	}
	return &Reconnector{
		maxDelay: maxDelay,
	}
}

// Reset clears the backoff state after a successful connection.
func (r *Reconnector) Reset() {
	r.attempts = 0
}

// NextDelay calculates the next delay duration based on the number of attempts.
// It uses predefined steps (1s, 2s, 5s, 10s, 30s, 60s max) and adds jitter.
func (r *Reconnector) NextDelay() time.Duration {
	delays := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		5 * time.Second,
		10 * time.Second,
		30 * time.Second,
	}

	var baseDelay time.Duration
	if r.attempts < len(delays) {
		baseDelay = delays[r.attempts]
	} else {
		baseDelay = r.maxDelay
	}

	if baseDelay > r.maxDelay {
		baseDelay = r.maxDelay
	}

	r.attempts++

	// Add jitter +/- 20%
	jitterVal := int64(baseDelay) * 40 / 100
	var jitter time.Duration
	if jitterVal > 0 {
		n, err := crand.Int(crand.Reader, big.NewInt(jitterVal))
		if err == nil {
			jitter = time.Duration(n.Int64()) - (baseDelay * 20 / 100)
		}
	}
	
	finalDelay := baseDelay + jitter

	if finalDelay < 0 {
		finalDelay = 0
	}
	
	return finalDelay
}

// Wait blocks until the next reconnect delay has elapsed or the context is cancelled.
func (r *Reconnector) Wait(ctx context.Context) error {
	delay := r.NextDelay()
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
