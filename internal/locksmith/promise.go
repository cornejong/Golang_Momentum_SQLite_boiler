package locksmith

import (
	"sync"
)

// Future represents a computation that will complete in the future
type Promise[T any] struct {
	result T
	err    error
	done   chan struct{}
	once   sync.Once
}

// NewFuture initializes a new Future and executes the computation in a goroutine
func NewPromise[T any](fn func() (T, error)) *Promise[T] {
	f := &Promise[T]{done: make(chan struct{})}

	go func() {
		result, err := fn()
		f.once.Do(func() {
			f.result = result
			f.err = err
			close(f.done)
		})
	}()

	return f
}

// Await blocks until the future is resolved and returns the result and error
func (f *Promise[T]) Await() (T, error) {
	<-f.done
	return f.result, f.err
}

// Then applies a transformation function to the future's result
func (f *Promise[T]) Then(fn func(T) T) *Promise[T] {
	return NewPromise(func() (T, error) {
		result, err := f.Await()
		if err != nil {
			return result, err
		}
		return fn(result), nil
	})
}
