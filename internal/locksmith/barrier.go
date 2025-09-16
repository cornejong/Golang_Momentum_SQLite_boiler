package locksmith

import (
	"sync"
)

// Barrier is a synchronization construct where N goroutines must wait before continuing.
// Once all goroutines reach the barrier, they are released simultaneously.
//
// Usage Example:
//
//	b := NewBarrier(3)
//	go func() {
//	    fmt.Println("Goroutine 1 reached barrier")
//	    b.Wait()
//	    fmt.Println("Goroutine 1 continues")
//	}()
//	go func() {
//	    fmt.Println("Goroutine 2 reached barrier")
//	    b.Wait()
//	    fmt.Println("Goroutine 2 continues")
//	}()
//	go func() {
//	    fmt.Println("Goroutine 3 reached barrier")
//	    b.Wait()
//	    fmt.Println("Goroutine 3 continues")
//	}()
type Barrier struct {
	mu      sync.Mutex
	cond    *sync.Cond
	count   int
	waiting int
}

// NewBarrier creates a new barrier that waits for `count` goroutines.
func NewBarrier(count int) *Barrier {
	b := &Barrier{count: count}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// Wait blocks until `count` goroutines reach the barrier, then releases all.
func (b *Barrier) Wait() {
	b.mu.Lock()
	b.waiting++
	if b.waiting == b.count {
		b.waiting = 0
		b.cond.Broadcast()
	} else {
		b.cond.Wait()
	}
	b.mu.Unlock()
}

// CyclicBarrier is a reusable synchronization point where N goroutines must wait before continuing.
// It resets automatically once all goroutines arrive.
//
// Usage Example:
//
//	cb := NewCyclicBarrier(3)
//	for i := 0; i < 6; i++ {
//	    go func(id int) {
//	        fmt.Printf("Goroutine %d reached barrier\n", id)
//	        cb.Wait()
//	        fmt.Printf("Goroutine %d continues\n", id)
//	    }(i)
//	}
type CyclicBarrier struct {
	mu      sync.Mutex
	cond    *sync.Cond
	count   int
	waiting int
	reset   bool
}

// NewCyclicBarrier creates a new cyclic barrier.
func NewCyclicBarrier(count int) *CyclicBarrier {
	cb := &CyclicBarrier{count: count}
	cb.cond = sync.NewCond(&cb.mu)
	return cb
}

// Wait blocks until `count` goroutines reach the barrier, then resets for reuse.
func (cb *CyclicBarrier) Wait() {
	cb.mu.Lock()
	cb.waiting++
	if cb.waiting == cb.count {
		cb.waiting = 0
		cb.cond.Broadcast()
	} else {
		cb.cond.Wait()
	}
	cb.mu.Unlock()
}
