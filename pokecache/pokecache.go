package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	internalStore map[string]cacheEntry
	mutexLock     *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		internalStore: make(map[string]cacheEntry),
		mutexLock:     &sync.Mutex{},
	}

	go cache.reapLoop(interval)

	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mutexLock.Lock()
	defer c.mutexLock.Unlock()
	c.internalStore[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutexLock.Lock()
	defer c.mutexLock.Unlock()

	entry, ok := c.internalStore[key]

	if ok {
		return entry.val, true
	} else {
		return nil, false
	}
}

func (c *Cache) Delete(key string) {
	c.mutexLock.Lock()
	defer c.mutexLock.Unlock()
	delete(c.internalStore, key)
}

func (c *Cache) reapLoop(interval time.Duration) {

	ticker := time.NewTicker(interval)

	for range ticker.C {
		for key, cacheEntry := range c.internalStore {
			now := time.Now()

			cacheEntryExpirationTime := cacheEntry.createdAt.Add(interval)
			if cacheEntryExpirationTime.Before(now) || cacheEntry.createdAt.Equal(now) {
				c.Delete(key)
			}
		}
	}
}
