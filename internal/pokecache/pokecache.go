package pokecache

import (
	"sync"
	"time"
)

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

type Cache struct {
	mu  sync.Mutex
	Mem map[string]CacheEntry
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var newEntry CacheEntry
	newEntry.CreatedAt = time.Now()
	newEntry.Val = val
	c.Mem[key] = newEntry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var data []byte
	entry, ok := c.Mem[key]
	if ok {
		data = entry.Val
	}
	return data, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		c.mu.Lock()
		for k, v := range c.Mem {
			if v.CreatedAt.Before(now.Add(-interval)) {
				delete(c.Mem, k)
			}
		}
		c.mu.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		Mem: make(map[string]CacheEntry),
	}

	go c.reapLoop(interval)

	return c
}
