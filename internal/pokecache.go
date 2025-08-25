package internal

import (
	"sync"
	"time"
)

type cacheEntry struct {
	val       []byte
	createdAt time.Time
}
type Cache struct {
	store    map[string]cacheEntry
	mu       sync.Mutex
	interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	newCache := Cache{store: make(map[string]cacheEntry), interval: interval}
	newCache.reapLoop()
	return &newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	cacheEntry := cacheEntry{
		val:       val,
		createdAt: time.Now(),
	}
	c.store[key] = cacheEntry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.store[key]
	if !ok {
		return nil, false
	}

	return entry.val, ok

}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)

	go func() {
		for {
			<-ticker.C
			c.mu.Lock()

			for k, v := range c.store {
				entryDuration := time.Since(v.createdAt)

				if entryDuration > c.interval {
					delete(c.store, k)
				}
			}
			c.mu.Unlock()
		}
	}()

}
