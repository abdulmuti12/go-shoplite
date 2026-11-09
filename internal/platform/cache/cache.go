package cache

import (
	"sync"
	"time"
)

// Cache is a small in-memory TTL cache. It is intentionally simple (no LRU)
// because it holds hot master data that is read far more often than written.
// Swap the backing store for Redis to go multi-instance; the Get/Set/
// Invalidate API the handlers use stays the same.
type Cache struct {
	mu     sync.RWMutex
	store  map[string]entry
	defTTL time.Duration
}

type entry struct {
	value     any
	expiresAt time.Time
}

// New creates a cache whose SetDefault uses defaultTTL.
func New(defaultTTL time.Duration) *Cache {
	if defaultTTL <= 0 {
		defaultTTL = 5 * time.Minute
	}
	c := &Cache{store: map[string]entry{}, defTTL: defaultTTL}
	go c.gc()
	return c
}

// gc periodically drops expired keys.
func (c *Cache) gc() {
	t := time.NewTicker(30 * time.Second)
	for range t.C {
		now := time.Now()
		c.mu.Lock()
		for k, e := range c.store {
			if e.expiresAt.Before(now) {
				delete(c.store, k)
			}
		}
		c.mu.Unlock()
	}
}

// Get returns the value and whether it was present and fresh.
func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	e, ok := c.store[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		c.delete(key)
		return nil, false
	}
	return e.value, true
}

// Set stores value under key with the given TTL.
func (c *Cache) Set(key string, value any, ttl time.Duration) {
	if ttl <= 0 {
		ttl = 1 * time.Minute
	}
	c.mu.Lock()
	c.store[key] = entry{value: value, expiresAt: time.Now().Add(ttl)}
	c.mu.Unlock()
}

// SetDefault stores value with the cache's default TTL.
func (c *Cache) SetDefault(key string, value any) {
	c.Set(key, value, c.defTTL)
}

// Invalidate removes every key whose name starts with the given prefix.
func (c *Cache) Invalidate(prefix string) {
	c.mu.Lock()
	for k := range c.store {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(c.store, k)
		}
	}
	c.mu.Unlock()
}

func (c *Cache) delete(key string) {
	c.mu.Lock()
	delete(c.store, key)
	c.mu.Unlock()
}
