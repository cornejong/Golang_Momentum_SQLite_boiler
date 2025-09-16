package locksmith

import "sync"

// Queue is a thread-safe, generic queue.
type Queue[T any] struct {
	mu    sync.Mutex
	cond  *sync.Cond
	queue []T
}

// NewQueue creates a new Queue.
func NewQueue[T any]() *Queue[T] {
	q := &Queue[T]{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

// Push adds an item to the queue.
func (q *Queue[T]) Push(item T) {
	q.mu.Lock()
	q.queue = append(q.queue, item)
	q.cond.Signal() // Wake up a waiting Pop call
	q.mu.Unlock()
}

// Pop removes and returns the next item (blocking if empty).
func (q *Queue[T]) Pop() T {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.queue) == 0 {
		q.cond.Wait() // Wait until an item is available
	}

	item := q.queue[0]
	q.queue = q.queue[1:]
	return item
}

// TryPop attempts to pop an item without blocking. Returns (item, true) if successful, or (zero value, false) if empty.
func (q *Queue[T]) TryPop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.queue) == 0 {
		var zero T
		return zero, false
	}

	item := q.queue[0]
	q.queue = q.queue[1:]
	return item, true
}

// Length returns the number of items in the queue.
func (q *Queue[T]) Length() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.queue)
}

// IsEmpty returns true if the queue is empty.
func (q *Queue[T]) IsEmpty() bool {
	return q.Length() == 0
}

// PushBatch adds multiple items to the queue.
func (q *Queue[T]) PushBatch(items []T) {
	q.mu.Lock()
	q.queue = append(q.queue, items...)
	q.cond.Broadcast() // Wake up all waiting Pop calls
	q.mu.Unlock()
}

// PopBatch removes up to 'n' items from the queue. Returns the actual number of items removed.
func (q *Queue[T]) PopBatch(n int) []T {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.queue) == 0 {
		q.cond.Wait()
	}

	if n > len(q.queue) {
		n = len(q.queue)
	}

	items := q.queue[:n]
	q.queue = q.queue[n:]
	return items
}
