package locksmith

import (
	"iter"
	"sync"
)

// MutexMap is a thread-safe map that supports basic operations.
type MutexMap[K comparable, V any] struct {
	mu sync.RWMutex
	m  map[K]V
}

// NewMutexMap creates a new MutexMap
func NewMutexMap[K comparable, V any]() *MutexMap[K, V] {
	return &MutexMap[K, V]{
		m: make(map[K]V),
	}
}

// NewMutexMap creates a new MutexMap with a capacity.
func NewMutexMapWithCapacity[K comparable, V any](capacity int) *MutexMap[K, V] {
	return &MutexMap[K, V]{
		m: make(map[K]V, capacity),
	}
}

// Set inserts or updates a value in the map.
func (mm *MutexMap[K, V]) Set(key K, value V) {
	mm.mu.Lock()
	mm.m[key] = value
	mm.mu.Unlock()
}

// Get retrieves a value from the map.
func (mm *MutexMap[K, V]) Get(key K) (V, bool) {
	mm.mu.RLock()
	val, ok := mm.m[key]
	mm.mu.RUnlock()
	return val, ok
}

func (mm *MutexMap[K, V]) GetOrGenerate(key K, generator func() V) V {
	if val, ok := mm.Get(key); ok {
		return val
	}

	val := generator()
	mm.Set(key, val)

	return val
}

// Exists checks if a key exists in the map.
func (mm *MutexMap[K, V]) Exists(key K) bool {
	mm.mu.RLock()
	_, ok := mm.m[key]
	mm.mu.RUnlock()
	return ok
}

// Delete removes a key from the map.
func (mm *MutexMap[K, V]) Delete(key K) {
	mm.mu.Lock()
	delete(mm.m, key)
	mm.mu.Unlock()
}

// Length returns the number of items in the map.
func (mm *MutexMap[K, V]) Length() int {
	mm.mu.RLock()
	length := len(mm.m)
	mm.mu.RUnlock()
	return length
}

// Iterate safely iterates over all elements by taking a snapshot.
func (mm *MutexMap[K, V]) Iterate(yield func(K, V) bool) {
	mm.mu.RLock()
	snapshot := make(map[K]V, len(mm.m)) // Take a snapshot
	for k, v := range mm.m {
		snapshot[k] = v
	}
	mm.mu.RUnlock() // Release lock early

	// Iterate over snapshot outside lock
	for key, value := range snapshot {
		if !yield(key, value) {
			return
		}
	}
}

func (mm *MutexMap[K, V]) Iterator() iter.Seq2[K, V] {
	return mm.Iterate
}
