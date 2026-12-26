// Package concurrency provides utilities for concurrent processing
package concurrency

import (
	"context"
	"errors"
	"sync"
)

// ErrPoolStopped is returned when a job is submitted to a stopped pool.
var ErrPoolStopped = errors.New("worker pool is stopped")

// WorkerPool provides a pool of workers for concurrent processing.
//
// Jobs are submitted with Submit and Wait blocks until every submitted job
// has finished. Stop waits for queued jobs to finish and then shuts the
// workers down; Submit after Stop returns false.
type WorkerPool struct {
	workers  int
	jobs     chan func()
	wg       sync.WaitGroup // running workers
	pending  sync.WaitGroup // submitted jobs that have not finished
	stopChan chan struct{}
	started  bool
	stopped  bool
	mu       sync.Mutex
}

// NewWorkerPool creates a new worker pool with the specified number of workers
func NewWorkerPool(workers int) *WorkerPool {
	if workers <= 0 {
		workers = 1
	}
	return &WorkerPool{
		workers:  workers,
		jobs:     make(chan func(), workers*2),
		stopChan: make(chan struct{}),
	}
}

// Start starts the worker pool. Calling it more than once has no effect.
func (p *WorkerPool) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stopped || p.started {
		return
	}
	p.started = true

	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
}

// Stop waits for submitted jobs to complete and stops the workers.
// It is safe to call more than once.
func (p *WorkerPool) Stop() {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	started := p.started
	p.mu.Unlock()

	if started {
		p.pending.Wait()
	}
	close(p.stopChan)
	p.wg.Wait()
}

// Submit submits a job to the worker pool.
// It returns false if the pool is stopped.
func (p *WorkerPool) Submit(job func()) bool {
	p.mu.Lock()
	if p.stopped {
		p.mu.Unlock()
		return false
	}
	p.pending.Add(1)
	p.mu.Unlock()

	select {
	case p.jobs <- job:
		return true
	case <-p.stopChan:
		p.pending.Done()
		return false
	}
}

// SubmitWithContext submits a job and waits for its result or for ctx to end.
// The job should respect context cancellation.
func (p *WorkerPool) SubmitWithContext(ctx context.Context, job func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	done := make(chan error, 1)
	if !p.Submit(func() { done <- job() }) {
		if err := ctx.Err(); err != nil {
			return err
		}
		return ErrPoolStopped
	}

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// worker is the internal worker goroutine
func (p *WorkerPool) worker() {
	defer p.wg.Done()

	for {
		select {
		case job := <-p.jobs:
			p.run(job)
		case <-p.stopChan:
			return
		}
	}
}

// run executes one job, recovering from panics so one bad job cannot
// take down the pool or leave Wait blocked forever.
func (p *WorkerPool) run(job func()) {
	defer p.pending.Done()
	defer func() { _ = recover() }()
	job()
}

// Wait blocks until every job submitted so far has finished.
func (p *WorkerPool) Wait() {
	p.pending.Wait()
}

// BatchProcessor processes items in batches with controlled concurrency
type BatchProcessor struct {
	batchSize  int
	maxWorkers int
}

// NewBatchProcessor creates a new batch processor
func NewBatchProcessor(batchSize, maxWorkers int) *BatchProcessor {
	if batchSize <= 0 {
		batchSize = 10
	}
	if maxWorkers <= 0 {
		maxWorkers = 5
	}
	return &BatchProcessor{
		batchSize:  batchSize,
		maxWorkers: maxWorkers,
	}
}

// Process processes items in batches
func (p *BatchProcessor) Process(ctx context.Context, items []interface{}, fn func([]interface{}) error) error {
	for i := 0; i < len(items); i += p.batchSize {
		if err := ctx.Err(); err != nil {
			return err
		}

		end := i + p.batchSize
		if end > len(items) {
			end = len(items)
		}

		batch := items[i:end]
		if err := fn(batch); err != nil {
			return err
		}
	}
	return nil
}

// ProcessWithConcurrency processes items in batches with concurrency
func (p *BatchProcessor) ProcessWithConcurrency(ctx context.Context, items []interface{}, fn func([]interface{}) error) error {
	pool := NewWorkerPool(p.maxWorkers)
	pool.Start()
	defer pool.Stop()

	var err error
	var mu sync.Mutex

	for i := 0; i < len(items); i += p.batchSize {
		if err := ctx.Err(); err != nil {
			return err
		}

		end := i + p.batchSize
		if end > len(items) {
			end = len(items)
		}

		batch := items[i:end]
		// Capture batch for closure
		batchCopy := make([]interface{}, len(batch))
		copy(batchCopy, batch)
		pool.Submit(func() {
			if e := fn(batchCopy); e != nil {
				mu.Lock()
				if err == nil {
					err = e
				}
				mu.Unlock()
			}
		})
	}

	pool.Wait()
	return err
}
