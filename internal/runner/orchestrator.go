package runner

import (
	"context"
	"golang.org/x/sync/semaphore"
)

// Mode dictates how a test should be executed relative to others.
type Mode string

const (
	ModeSequential Mode = "SEQUENTIAL"
	ModeParallel   Mode = "PARALLEL"
)

// TestRun represents an execution of a test step or suite.
type TestRun struct {
	ID      string
	Request Request
	Mode    Mode
}

// Streamer is an interface for sending real-time test updates to the cloud.
type Streamer interface {
	SendStarted(ctx context.Context, testRunID string)
	SendCompleted(ctx context.Context, testRunID string, result *Result)
}

// Orchestrator manages the concurrent execution of multiple test runs.
type Orchestrator struct {
	executor *Executor
	sem      *semaphore.Weighted
	streamer Streamer
}

// NewOrchestrator creates a new orchestrator with bounded concurrency.
func NewOrchestrator(executor *Executor, maxConcurrent int64, streamer Streamer) *Orchestrator {
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}
	return &Orchestrator{
		executor: executor,
		sem:      semaphore.NewWeighted(maxConcurrent),
		streamer: streamer,
	}
}

// Run executes a list of test runs, respecting their concurrency mode.
func (o *Orchestrator) Run(ctx context.Context, runs []TestRun) map[string]*Result {
	results := make(map[string]*Result)
	
	// Create channels for communication
	resCh := make(chan struct {
		id  string
		res *Result
	}, len(runs))

	var parallelCount int

	for _, tr := range runs {
		if tr.Mode == ModeSequential {
			// A sequential test must wait for all currently executing parallel tests to finish.
			// The easiest way is to acquire the full weight of the semaphore, 
			// blocking until the pool is empty, run it, and release it.
			_ = o.sem.Acquire(ctx, 1) // wait for a slot
			
			// Actually, to force true sequentiality, we could acquire the full semaphore weight, 
			// but we don't store the max capacity easily in standard semaphore.
			// Instead, we can just wait for all dispatched parallel runs to finish.
			for i := 0; i < parallelCount; i++ {
				out := <-resCh
				results[out.id] = out.res
			}
			parallelCount = 0

			// Now run sequentially
			if o.streamer != nil {
				o.streamer.SendStarted(ctx, tr.ID)
			}
			res := o.executor.Execute(ctx, tr.Request)
			if o.streamer != nil {
				o.streamer.SendCompleted(ctx, tr.ID, res)
			}
			results[tr.ID] = res
			
		} else {
			// ModeParallel
			if err := o.sem.Acquire(ctx, 1); err != nil {
				// Context cancelled
				return results
			}
			parallelCount++
			
			go func(run TestRun) {
				defer o.sem.Release(1)
				if o.streamer != nil {
					o.streamer.SendStarted(ctx, run.ID)
				}
				res := o.executor.Execute(ctx, run.Request)
				if o.streamer != nil {
					o.streamer.SendCompleted(ctx, run.ID, res)
				}
				resCh <- struct {
					id  string
					res *Result
				}{run.ID, res}
			}(tr)
		}
	}

	// Wait for any remaining parallel runs
	for i := 0; i < parallelCount; i++ {
		out := <-resCh
		results[out.id] = out.res
	}

	return results
}
