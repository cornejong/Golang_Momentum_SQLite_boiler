package locksmith

import (
	"container/list"
	"sync"
	"time"
)

// LRUCache is a thread-safe Least Recently Used (LRU) cache.
//
// Usage Example:
//
//	cache := NewLRUCacheut("A", 1)
//	cache.Put("B", 2)
//	fmt.Println(cache.Get("A")) // Returns 1, true
type LRUCache[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	cache    map[K]*list.Element
	lruList  *list.List
	ttl      time.Duration
}

// entry stores a key-value pair for linked list nodes.
type lru_entry[K comparable, V any] struct {
	Key              K
	Value            V
	ExpiresAt        time.Time  // Expiry time for TTL
	QuarantinedUntil *time.Time // Flag to indicate if the item is quarantined
}

// NewLRUCache creates a new LRU cache with a given capacity.
func NewLRUCache[K comparable, V any](capacity int) *LRUCache[K, V] {
	if capacity <= 0 {
		// TODO: Lets not panic here,...
		panic("LRUCache capacity must be greater than 0")
	}

	// TODO: Make the ttl an option
	return &LRUCache[K, V]{
		capacity: capacity,
		cache:    make(map[K]*list.Element),
		lruList:  list.New(),
		ttl:      time.Minute * 5,
	}
}

// Get retrieves a value from the cache. Moves the accessed item to the front of the LRU list.
func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var zero V
	if elem, found := c.cache[key]; found {
		entry := *elem.Value.(*lru_entry[K, V])
		// check if its still ok
		if time.Until(entry.ExpiresAt) < time.Duration(0) {
			q := time.Now().Add(c.ttl)
			elem.Value.(*lru_entry[K, V]).QuarantinedUntil = &q
			c.lruList.MoveToBack(elem)

			return zero, false
		}

		c.lruList.MoveToFront(elem)
		return entry.Value, true
	}

	return zero, false
}

// Put inserts a key-value pair into the cache. If full, removes the least recently used item.
func (c *LRUCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If key exists, update value and move to front
	if elem, found := c.cache[key]; found {
		elem.Value.(*entry[K, V]).value = value
		c.lruList.MoveToFront(elem)
		return
	}

	// If cache is at capacity, remove LRU item
	if len(c.cache) >= c.capacity {
		c.evict()
	}

	expiresAt := time.Now().Add(c.ttl)

	// Insert new item at front
	elem := c.lruList.PushFront(&lru_entry[K, V]{key, value, expiresAt, nil})
	c.cache[key] = elem
}

// evict removes the least recently used (LRU) item from the cache.
func (c *LRUCache[K, V]) evict() {
	lruElem := c.lruList.Back()
	if lruElem != nil {
		c.lruList.Remove(lruElem)
		delete(c.cache, lruElem.Value.(*entry[K, V]).key)
	}
}

// Remove deletes a key from the cache.
func (c *LRUCache[K, V]) Remove(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, found := c.cache[key]; found {
		c.lruList.Remove(elem)
		delete(c.cache, key)
	}
}

// Size returns the number of items currently in the cache.
func (c *LRUCache[K, V]) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.cache)
}
