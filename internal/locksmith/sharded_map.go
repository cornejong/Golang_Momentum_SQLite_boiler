package locksmith

import (
	"fmt"
	"hash/fnv"
	"sync"
)

// shardCount determines how many shards we use.
const shardCount = 16

// ShardedMap is a thread-safe map using sharding to reduce lock contention.
type ShardedMap[K comparable, V any] struct {
	shards [shardCount]struct {
		sync.RWMutex
		m map[K]V
	}
}

// NewShardedMap creates a new sharded map.
func NewShardedMap[K comparable, V any]() *ShardedMap[K, V] {
	sm := &ShardedMap[K, V]{}
	for i := 0; i < shardCount; i++ {
		sm.shards[i].m = make(map[K]V)
	}
	return sm
}

// getShard selects the appropriate shard based on the key's hash.
func (sm *ShardedMap[K, V]) getShard(key K) *struct {
	sync.RWMutex
	m map[K]V
} {
	hash := fnv.New32a()
	hash.Write([]byte(fmt.Sprintf("%v", key))) // Hashing the key
	return &sm.shards[hash.Sum32()%shardCount]
}

// Set inserts or updates a value in the map.
func (sm *ShardedMap[K, V]) Set(key K, value V) {
	shard := sm.getShard(key)
	shard.Lock()
	shard.m[key] = value
	shard.Unlock()
}

// Get retrieves a value from the map.
func (sm *ShardedMap[K, V]) Get(key K) (V, bool) {
	shard := sm.getShard(key)
	shard.RLock()
	val, ok := shard.m[key]
	shard.RUnlock()
	return val, ok
}

// Delete removes a key from the map.
func (sm *ShardedMap[K, V]) Delete(key K) {
	shard := sm.getShard(key)
	shard.Lock()
	delete(shard.m, key)
	shard.Unlock()
}

// Length returns the total number of elements.
func (sm *ShardedMap[K, V]) Length() int {
	count := 0
	for i := 0; i < shardCount; i++ {
		sm.shards[i].RLock()
		count += len(sm.shards[i].m)
		sm.shards[i].RUnlock()
	}
	return count
}
