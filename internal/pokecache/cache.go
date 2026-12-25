package pokecache

import "fmt"

type Cache struct {
	entries map[string][]byte
}

func NewCache() Cache {
	return Cache{
		entries: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) error {
	if c.entries == nil {
		return fmt.Errorf("Cache haven't been initialized")
	}

	c.entries[key] = val
	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	value, exist := c.entries[key]

	if !exist {
		return nil, false
	}

	return value, true
}
