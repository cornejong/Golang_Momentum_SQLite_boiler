package locksmith

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Future represents a value that will be available at some point in the future.
type Future[T any] struct {
	mu    sync.Mutex
	cond  *sync.Cond
	value T
	set   bool
}

// NewFuture creates a new Future.
func NewFuture[T any]() *Future[T] {
	f := &Future[T]{}
	f.cond = sync.NewCond(&f.mu)
	return f
}

// Set assigns a value to the Future and unblocks all waiting goroutines.
// Returns an error if the value has already been set.
func (f *Future[T]) Set(value T) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.set {
		return errors.New("future value already set")
	}
	f.value = value
	f.set = true
	f.cond.Broadcast() // Unblocks all waiting goroutines
	return nil
}

// Get waits indefinitely for the value to be set and then returns it.
func (f *Future[T]) Get() T {
	f.mu.Lock()
	for !f.set {
		f.cond.Wait()
	}
	val := f.value
	f.mu.Unlock()
	return val
}

// GetWithTimeout waits for a value up to the specified timeout duration.
// Returns (zero value, false) if the timeout occurs before the value is set.
func (f *Future[T]) GetWithTimeout(timeout time.Duration) (T, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	done := make(chan struct{})
	go func() {
		f.mu.Lock()
		for !f.set {
			f.cond.Wait()
		}
		close(done)
		f.mu.Unlock()
	}()

	select {
	case <-done:
		return f.value, true
	case <-time.After(timeout):
		var zero T
		return zero, false
	}
}

func (f *Future[T]) GetWithContext(ctx context.Context) (T, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	done := make(chan struct{})
	go func() {
		f.mu.Lock()
		for !f.set {
			f.cond.Wait()
		}
		close(done)
		f.mu.Unlock()
	}()

	select {
	case <-done:
		return f.value, true
	case <-ctx.Done():
		var zero T
		return zero, false
	}
}

// TryGet attempts to retrieve the value without blocking. Returns (value, true) if set, otherwise (zero, false).
func (f *Future[T]) TryGet() (T, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.value, f.set
}
