package connection

import (
	"testing"
	"time"
)

func TestReconnector(t *testing.T) {
	maxDelay := 60 * time.Second
	r := NewReconnector(maxDelay)

	// Expected base delays: 1s, 2s, 5s, 10s, 30s, 60s
	// Each can have +/- 20% jitter.
	expectedBases := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		5 * time.Second,
		10 * time.Second,
		30 * time.Second,
		60 * time.Second, // Max delay
		60 * time.Second,
	}

	for i, base := range expectedBases {
		delay := r.NextDelay()
		minExpected := base - (base * 20 / 100)
		maxExpected := base + (base * 20 / 100)

		if delay < minExpected || delay > maxExpected {
			t.Errorf("Attempt %d: expected delay between %v and %v, got %v", i+1, minExpected, maxExpected, delay)
		}
	}

	// Test reset
	r.Reset()
	if r.attempts != 0 {
		t.Errorf("expected attempts to be 0 after reset, got %d", r.attempts)
	}

	delayAfterReset := r.NextDelay()
	minExpectedReset := 1*time.Second - (1 * time.Second * 20 / 100)
	maxExpectedReset := 1*time.Second + (1 * time.Second * 20 / 100)
	if delayAfterReset < minExpectedReset || delayAfterReset > maxExpectedReset {
		t.Errorf("After reset: expected delay between %v and %v, got %v", minExpectedReset, maxExpectedReset, delayAfterReset)
	}
}
