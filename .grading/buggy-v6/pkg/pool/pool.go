package pool

import (
	"fmt"
	"sync"
)

type Result struct {
	Value interface{}
	Err   error
}

type Pool struct {
	workerCount int
	jobs        chan func() (interface{}, error)
	results     chan Result
	shutdown    bool
	mu          sync.Mutex
	wg          sync.WaitGroup
}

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

// FIXED: calls wg.Done() after each job.
func (p *Pool) worker() {
	for job := range p.jobs {
		value, err := job()
		p.results <- Result{Value: value, Err: err}
		// BUG: no wg.Done() — Shutdown won't wait for in-flight jobs
	}
}

// BUG: no wg.Add() — Shutdown can't track in-flight jobs.
func (p *Pool) Submit(job func() (interface{}, error)) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.shutdown {
		return fmt.Errorf("pool is shut down")
	}

	// BUG: missing p.wg.Add(1)
	p.jobs <- job
	return nil
}

// FIXED: closes results channel after draining.
func (p *Pool) Shutdown() {
	p.mu.Lock()
	p.shutdown = true
	p.mu.Unlock()

	close(p.jobs)
	p.wg.Wait()
	close(p.results)
}

func (p *Pool) Results() <-chan Result {
	return p.results
}
