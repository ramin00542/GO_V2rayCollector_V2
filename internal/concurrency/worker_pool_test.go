package concurrency

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestWaitWaitsForAllJobs(t *testing.T) {
	pool := NewWorkerPool(5)
	pool.Start()
	defer pool.Stop()

	var done int64
	for i := 0; i < 50; i++ {
		pool.Submit(func() {
			time.Sleep(5 * time.Millisecond)
			atomic.AddInt64(&done, 1)
		})
	}
	pool.Wait()

	if got := atomic.LoadInt64(&done); got != 50 {
		t.Fatalf("Wait returned with %d of 50 jobs finished", got)
	}
}

func TestStopIsIdempotentAndRejectsLateSubmits(t *testing.T) {
	pool := NewWorkerPool(2)
	pool.Start()
	pool.Stop()
	pool.Stop()

	if pool.Submit(func() {}) {
		t.Fatal("Submit after Stop should return false")
	}
}

func TestStopFinishesQueuedJobs(t *testing.T) {
	pool := NewWorkerPool(1)
	pool.Start()

	var done int64
	for i := 0; i < 5; i++ {
		pool.Submit(func() {
			time.Sleep(2 * time.Millisecond)
			atomic.AddInt64(&done, 1)
		})
	}
	pool.Stop()

	if got := atomic.LoadInt64(&done); got != 5 {
		t.Fatalf("Stop returned with %d of 5 jobs finished", got)
	}
}

func TestPanickingJobDoesNotBlockWait(t *testing.T) {
	pool := NewWorkerPool(2)
	pool.Start()
	defer pool.Stop()

	pool.Submit(func() { panic("boom") })
	var ran int64
	pool.Submit(func() { atomic.AddInt64(&ran, 1) })

	finished := make(chan struct{})
	go func() { pool.Wait(); close(finished) }()

	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait blocked after a panicking job")
	}
	if atomic.LoadInt64(&ran) != 1 {
		t.Fatal("other jobs should still run")
	}
}

func TestSubmitWithContext(t *testing.T) {
	pool := NewWorkerPool(1)
	pool.Start()
	defer pool.Stop()

	want := errors.New("job failed")
	if err := pool.SubmitWithContext(context.Background(), func() error { return want }); !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := pool.SubmitWithContext(ctx, func() error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestProcessWithConcurrencyReturnsError(t *testing.T) {
	items := make([]interface{}, 25)
	for i := range items {
		items[i] = i
	}
	want := errors.New("bad batch")
	var batches int64

	p := NewBatchProcessor(5, 3)
	err := p.ProcessWithConcurrency(context.Background(), items, func(batch []interface{}) error {
		time.Sleep(5 * time.Millisecond)
		atomic.AddInt64(&batches, 1)
		if batch[0].(int) == 20 {
			return want
		}
		return nil
	})

	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
	if got := atomic.LoadInt64(&batches); got != 5 {
		t.Fatalf("processed %d batches, want 5", got)
	}
}
