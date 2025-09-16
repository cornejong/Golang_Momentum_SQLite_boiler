package locksmith

import (
	"sync"
)

// ErrGroup runs multiple goroutines and collects errors.
//
// Usage Example:
//
//	g := NewErrGroup()
//	g.Go(func() error { return errors.New("task 1 failed") })
//	g.Go(func() error { return nil }) // No error
//	err := g.Wait() // Returns first error encountered
type ErrGroup struct {
	mu  sync.Mutex
	wg  sync.WaitGroup
	err error
}

// NewErrGroup creates a new ErrGroup.
func NewErrGroup() *ErrGroup {
	return &ErrGroup{}
}

// Go starts a new goroutine and captures any errors.
func (g *ErrGroup) Go(fn func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(); err != nil {
			g.mu.Lock()
			if g.err == nil {
				g.err = err
			}
			g.mu.Unlock()
		}
	}()
}

// Wait blocks until all goroutines finish and returns the first error found.
func (g *ErrGroup) Wait() error {
	g.wg.Wait()
	return g.err
}
