package locksmith

import (
	"sync"
	"time"
)

type atomicItem struct {
	value      interface{}
	expiration int64
}

type AtomicCache struct {
	data               sync.Map
	mutex              sync.Mutex
	maxSize            int
	useLRU             bool
	quarantine         bool
	quarantineDuration time.Duration
	keys               []string
	quarantineItems    map[string]int64
}

// NewAtomicCache creates a new AtomicCache with optional LRU and quarantine functionality
func NewAtomicCache(maxSize int, quarantine bool, quarantineDuration time.Duration) *AtomicCache {
	return &AtomicCache{
		maxSize:            maxSize,
		useLRU:             maxSize > 0,
		quarantine:         quarantine,
		quarantineDuration: quarantineDuration,
		keys:               make([]string, 0, maxSize),
		quarantineItems:    make(map[string]int64),
	}
}

// Set adds a key-value pair to the cache with an optional TTL (in seconds)
func (c *AtomicCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	expiration := time.Now().Add(ttl).UnixNano()
	if ttl == 0 {
		expiration = 0 // No expiration
	}

	if c.useLRU {
		if _, exists := c.data.Load(key); !exists {
			c.keys = append(c.keys, key)
		}
		if len(c.keys) > c.maxSize {
			c.evict()
		}
	}

	c.data.Store(key, atomicItem{
		value:      value,
		expiration: expiration,
	})
}

// Get retrieves a value from the cache, returns nil if not found or expired
func (c *AtomicCache) Get(key string) (interface{}, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	val, ok := c.data.Load(key)
	if !ok {
		return nil, false
	}

	it := val.(atomicItem)
	if it.expiration > 0 && time.Now().UnixNano() > it.expiration {
		c.data.Delete(key)
		c.removeKey(key)
		return nil, false
	}

	// Move accessed item to the front if using LRU
	if c.useLRU {
		c.promoteKey(key)
	}

	return it.value, true
}

// Delete removes an item from the cache
func (c *AtomicCache) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data.Delete(key)
	c.removeKey(key)
}

// Cleanup removes expired items from the cache
func (c *AtomicCache) Cleanup() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data.Range(func(key, value interface{}) bool {
		it := value.(atomicItem)
		if it.expiration > 0 && time.Now().UnixNano() > it.expiration {
			c.data.Delete(key)
			c.removeKey(key.(string))
		}
		return true
	})
}

// evict moves the least recently used item to quarantine before deletion
func (c *AtomicCache) evict() {
	if len(c.keys) == 0 {
		return
	}
	lruKey := c.keys[0]
	c.keys = c.keys[1:]

	if c.quarantine {
		c.quarantineItems[lruKey] = time.Now().Add(c.quarantineDuration).UnixNano()
		return
	}

	c.data.Delete(lruKey)
}

// ProcessQuarantine removes items after their quarantine duration expires
func (c *AtomicCache) ProcessQuarantine() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now().UnixNano()
	for key, expiry := range c.quarantineItems {
		if now > expiry {
			delete(c.quarantineItems, key)
			c.data.Delete(key)
		}
	}
}

// removeKey removes a key from the LRU tracking slice
func (c *AtomicCache) removeKey(key string) {
	for i, k := range c.keys {
		if k == key {
			c.keys = append(c.keys[:i], c.keys[i+1:]...)
			break
		}
	}
}

// promoteKey moves a key to the end to mark it as recently used
func (c *AtomicCache) promoteKey(key string) {
	c.removeKey(key)
	c.keys = append(c.keys, key)
}
