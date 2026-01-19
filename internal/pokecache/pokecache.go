package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	interval time.Duration
	entries  map[string]cacheEntry
	mu       sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cached := Cache{
		interval: interval,
		entries:  make(map[string]cacheEntry),
	}
	go cached.reapLoop()
	return &cached
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.entries[key]
	if ok {
		return v.val, true
	} else {
		return nil, false
	}
}

func (c *Cache) reapLoop() {
	timed := time.NewTicker(c.interval)
	defer timed.Stop()
	for range timed.C {
		c.mu.Lock()
		for key, ent := range c.entries {
			if time.Since(ent.createdAt) > c.interval {
				delete(c.entries, key)
			}
		}
		c.mu.Unlock()
	}
}
