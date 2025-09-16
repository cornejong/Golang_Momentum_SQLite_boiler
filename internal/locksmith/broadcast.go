package locksmith

import (
	"sync"
)

// Broadcast[T] sends a message to multiple channels at once (like a broadcast to all subscribers).
//
// Usage Example:
//
//	broadcast := NewBroadcast[int]()
//	ch1, ch2 := broadcast.Subscribe(), broadcast.Subscribe()
//	broadcast.Send(42)
//	fmt.Println(<-ch1, <-ch2) // Will print 42 from both channels
type Broadcast[T any] struct {
	sync.Mutex
	channels []chan T
}

// NewBroadcast creates a new Broadcast instance.
func NewBroadcast[T any]() *Broadcast[T] {
	return &Broadcast[T]{}
}

// Subscribe returns a new channel that will receive broadcasts.
func (b *Broadcast[T]) Subscribe() chan T {
	b.Lock()
	defer b.Unlock()

	ch := make(chan T)
	b.channels = append(b.channels, ch)
	return ch
}

// Send broadcasts a message to all subscribers.
func (b *Broadcast[T]) Send(msg T) {
	b.Lock()
	defer b.Unlock()

	for _, ch := range b.channels {
		go func(c chan T) {
			c <- msg
		}(ch)
	}
}
