package locksmith

import (
	"sync/atomic"
)

// AtomicValue is a generic type-safe wrapper around sync/atomic.Value.
type AtomicValue[T any] struct {
	v atomic.Value
}

// NewAtomicValue creates an AtomicValue with an initial value.
func NewAtomicValue[T any](initial T) *AtomicValue[T] {
	av := &AtomicValue[T]{}
	av.Store(initial)
	return av
}

// Load retrieves the current value.
func (av *AtomicValue[T]) Load() T {
	val := av.v.Load()
	if val == nil {
		var zero T
		return zero
	}
	return val.(T)
}

// Store updates the value atomically.
func (av *AtomicValue[T]) Store(value T) {
	av.v.Store(value)
}

// Swap replaces the value and returns the old value.
func (av *AtomicValue[T]) Swap(newVal T) T {
	old := av.v.Swap(newVal)
	if old == nil {
		var zero T
		return zero
	}
	return old.(T)
}

// CompareAndSwap performs a CAS operation on the value.
func (av *AtomicValue[T]) CompareAndSwap(old, new T) bool {
	return av.v.CompareAndSwap(old, new)
}
