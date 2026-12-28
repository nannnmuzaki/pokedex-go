package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	entries map[string]cacheEntry
	mu      sync.RWMutex
}

type cacheEntry struct {
	val       []byte
	createdAt time.Time
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{entries: map[string]cacheEntry{}}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) Add(key string, val []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		return fmt.Errorf("Cache haven't been initialized")
	}

	c.entries[key] = cacheEntry{val: val, createdAt: time.Now()}
	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, exist := c.entries[key]

	if !exist {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.reap(interval)
	}
}

func (c *Cache) reap(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cutoff := time.Now().Add(-interval)
	for key, val := range c.entries {
		if val.createdAt.Before(cutoff) {
			delete(c.entries, key)
		}
	}
}
