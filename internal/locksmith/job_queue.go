package locksmith

import (
	"sync"
)

// JobQueue is a thread-safe queue for jobs.
type JobQueue[T any] struct {
	mu    sync.Mutex
	cond  *sync.Cond
	queue []T
}

// NewJobQueue creates a new job queue.
func NewJobQueue[T any]() *JobQueue[T] {
	jq := &JobQueue[T]{}
	jq.cond = sync.NewCond(&jq.mu)
	return jq
}

// Push adds a job to the queue.
func (jq *JobQueue[T]) Push(job T) {
	jq.mu.Lock()
	jq.queue = append(jq.queue, job)
	jq.cond.Signal()
	jq.mu.Unlock()
}

// Pop removes and returns the next job (blocking if empty).
func (jq *JobQueue[T]) Pop() T {
	jq.mu.Lock()
	defer jq.mu.Unlock()

	for len(jq.queue) == 0 {
		jq.cond.Wait()
	}

	job := jq.queue[0]
	jq.queue = jq.queue[1:]
	return job
}

// Length returns the number of jobs in the queue.
func (jq *JobQueue[T]) Length() int {
	jq.mu.Lock()
	defer jq.mu.Unlock()
	return len(jq.queue)
}
