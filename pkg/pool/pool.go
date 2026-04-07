package pool

import (
	"sync"
)

// Result holds the output of a completed job.
type Result struct {
	Value interface{}
	Err   error
}

// Pool is a worker pool that processes submitted jobs concurrently.
type Pool struct {
	workerCount int
	jobs        chan func() (interface{}, error)
	results     chan Result
	shutdown    bool
	mu          sync.Mutex
	wg          sync.WaitGroup
}

// NewPool creates a new worker pool with the given number of workers.
func NewPool(workerCount int) *Pool {
	if workerCount <= 0 {
		workerCount = 1
	}

	p := &Pool{
		workerCount: workerCount,
		jobs:        make(chan func() (interface{}, error), workerCount*2),
		results:     make(chan Result, workerCount*2),
	}

	for i := 0; i < workerCount; i++ {
		go p.worker()
	}

	return p
}

// worker processes jobs from the jobs channel.
func (p *Pool) worker() {
	for job := range p.jobs {
		value, err := job()
		p.results <- Result{Value: value, Err: err}
		// BUG 6: wg.Done() should be called here but isn't
		// This means Shutdown() won't wait for in-flight jobs
	}
}

// Submit adds a job to the pool for processing.
// BUG 4: panics after Shutdown instead of returning an error.
func (p *Pool) Submit(job func() (interface{}, error)) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.shutdown {
		// BUG: panics instead of returning error
		panic("submit on closed pool")
	}

	// BUG 6 (part 2): no wg.Add() before sending job
	p.jobs <- job
	return nil
}

// Shutdown signals workers to stop after completing current jobs.
// BUG 5: results channel is never closed, causing consumer goroutine leaks.
func (p *Pool) Shutdown() {
	p.mu.Lock()
	p.shutdown = true
	p.mu.Unlock()

	close(p.jobs)
	p.wg.Wait()
	// BUG 5: should close(p.results) here
}

// Results returns the channel of completed job results.
func (p *Pool) Results() <-chan Result {
	return p.results
}
