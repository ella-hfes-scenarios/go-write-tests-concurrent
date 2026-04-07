package cache

import (
	"sync"
	"time"
)

// entry holds a cached value and its expiration time.
type entry struct {
	value     interface{}
	expiresAt time.Time
}

// Cache is a thread-safe in-memory key-value store with TTL support.
type Cache struct {
	mu         sync.RWMutex
	items      map[string]entry
	defaultTTL time.Duration
}

// NewCache creates a new Cache with the given default TTL.
func NewCache(defaultTTL time.Duration) *Cache {
	return &Cache{
		items:      make(map[string]entry),
		defaultTTL: defaultTTL,
	}
}

// SetWithTTL stores a value with a custom TTL.
// BUG 3: doesn't update TTL when overwriting an existing key.
func (c *Cache) SetWithTTL(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.items[key]; exists {
		// BUG: only updates value, keeps old TTL
		old := c.items[key]
		old.value = value
		c.items[key] = old
		return
	}
	c.items[key] = entry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

// Set stores a value with the default TTL (method version).
func (c *Cache) Set(key string, value interface{}) {
	c.SetWithTTL(key, value, c.defaultTTL)
}

// Get retrieves a value from the cache.
// BUG 1: doesn't check TTL expiry — returns expired entries.
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	// BUG: should check if e.expiresAt.Before(time.Now())
	return e.value, true
}

// Delete removes an entry from the cache.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// Size returns the number of entries in the cache (including expired ones).
func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// Cleanup removes all expired entries from the cache.
// BUG 2: race condition — iterates without holding the lock, then locks to delete.
func (c *Cache) Cleanup() {
	now := time.Now()
	// BUG: reading c.items without lock
	var expiredKeys []string
	for key, e := range c.items {
		if e.expiresAt.Before(now) {
			expiredKeys = append(expiredKeys, key)
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, key := range expiredKeys {
		delete(c.items, key)
	}
}
