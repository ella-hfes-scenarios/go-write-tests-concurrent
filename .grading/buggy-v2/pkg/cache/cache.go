package cache

import (
	"sync"
	"time"
)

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

func NewCache(defaultTTL time.Duration) *Cache {
	return &Cache{
		items:      make(map[string]entry),
		defaultTTL: defaultTTL,
	}
}

func (c *Cache) Set(key string, value interface{}) {
	c.SetWithTTL(key, value, c.defaultTTL)
}

// FIXED: always updates both value and TTL.
func (c *Cache) SetWithTTL(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

// FIXED: checks TTL expiry before returning.
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if e.expiresAt.Before(time.Now()) {
		return nil, false
	}
	return e.value, true
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// BUG: race condition — iterates without holding the lock, then locks to delete.
func (c *Cache) Cleanup() {
	now := time.Now()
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
