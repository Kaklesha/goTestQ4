package common

import (
	"sync"
	"time"
)

type Cache[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]cacheData[V]
	ttl  time.Duration
}

type cacheData[V any] struct {
	value   V
	validTo time.Time
}

func NewCache[K comparable, V any](ttl time.Duration) *Cache[K, V] {
	return &Cache[K, V]{
		data: make(map[K]cacheData[V]),
		ttl:  ttl,
	}
}

func (c *Cache[K, V]) SetCache(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = cacheData[V]{
		value:   value,
		validTo: time.Now().Add(c.ttl),
	}
}

func (c *Cache[K, V]) GetValidCache(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cacheData, found := c.data[key]
	if !found {
		return cacheData.value, false
	}
	if time.Now().After(cacheData.validTo) {
		return cacheData.value, false
	}
	return cacheData.value, true
}
