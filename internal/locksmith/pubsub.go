package locksmith

import (
	"sync"
)

// PubSub[T] is a simple publish-subscribe system where multiple subscribers can receive messages from a publisher.
//
// Usage Example:
//
//	pubSub := NewPubSub[int]()
//	pubSub.Subscribe(func(msg int) { fmt.Println("Received:", msg) })
//	pubSub.Publish(42) // Will print "Received: 42"
type PubSub[T any] struct {
	sync.Mutex
	subscribers []chan T
}

// NewPubSub creates a new PubSub instance.
func NewPubSub[T any]() *PubSub[T] {
	return &PubSub[T]{}
}

// Subscribe adds a new subscriber to the PubSub.
func (ps *PubSub[T]) Subscribe() chan T {
	ps.Lock()
	defer ps.Unlock()

	ch := make(chan T)
	ps.subscribers = append(ps.subscribers, ch)
	return ch
}

// Publish sends a message to all subscribers.
func (ps *PubSub[T]) Publish(msg T) {
	ps.Lock()
	defer ps.Unlock()

	for _, subscriber := range ps.subscribers {
		go func(sub chan T) {
			sub <- msg
		}(subscriber)
	}
}
