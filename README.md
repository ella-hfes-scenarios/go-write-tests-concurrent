# Go Concurrent Data Structures — Test-Writing Exercise

## Problem Statement

You have been given two concurrent data structures with **no tests**:
1. A **TTL cache** — thread-safe key-value store with expiration
2. A **worker pool** — goroutine pool for parallel job processing

Your task is to **write comprehensive tests** that:
1. Verify correctness under both sequential and concurrent usage
2. Test edge cases (expiry, shutdown, error conditions)
3. Detect race conditions (tests should pass with `go test -race`)
4. Catch any bugs in the implementation

**There are bugs hidden in this code.** Your tests should find them.

## Package Structure

```
pkg/cache/
  cache.go     — TTL cache: Get, Set, Delete, Cleanup, Size
pkg/pool/
  pool.go      — Worker pool: Submit, Shutdown, Results
```

## Cache API

```go
// NewCache creates a cache with a default TTL for entries.
func NewCache(defaultTTL time.Duration) *Cache

// Set stores a value with the default TTL.
func (c *Cache) Set(key string, value interface{})

// SetWithTTL stores a value with a custom TTL.
func (c *Cache) SetWithTTL(key string, value interface{}, ttl time.Duration)

// Get retrieves a value. Returns (value, true) if found and not expired.
func (c *Cache) Get(key string) (interface{}, bool)

// Delete removes an entry.
func (c *Cache) Delete(key string)

// Size returns the number of entries (including expired but not yet cleaned up).
func (c *Cache) Size() int

// Cleanup removes all expired entries.
func (c *Cache) Cleanup()
```

## Pool API

```go
// NewPool creates a worker pool with the given number of workers.
func NewPool(workerCount int) *Pool

// Submit adds a job to the pool. Returns an error if the pool is shut down.
func (p *Pool) Submit(job func() (interface{}, error)) error

// Shutdown signals workers to stop and waits for in-flight jobs to complete.
func (p *Pool) Shutdown()

// Results returns the channel of completed job results.
func (p *Pool) Results() <-chan Result
```

## Writing Tests

Create test files:
- `pkg/cache/cache_test.go`
- `pkg/pool/pool_test.go`

Key areas to test:
- Basic CRUD operations
- TTL expiration behavior
- Concurrent read/write safety
- Pool job submission and result collection
- Graceful shutdown behavior
- Edge cases (nil values, zero TTL, submit after shutdown)

## Running Tests

```bash
go test -v -race ./pkg/...
```
