package locksmith

import (
	"sync"
)

// WorkerPool manages a pool of goroutines to execute tasks.
type WorkerPool struct {
	wg      sync.WaitGroup
	tasks   chan func()
	workers int
}

// NewWorkerPool creates a WorkerPool with a fixed number of workers.
func NewWorkerPool(workerCount int, queueSize int) *WorkerPool {
	wp := &WorkerPool{
		tasks:   make(chan func(), queueSize),
		workers: workerCount,
	}
	wp.startWorkers()
	return wp
}

// startWorkers initializes worker goroutines.
func (wp *WorkerPool) startWorkers() {
	for i := 0; i < wp.workers; i++ {
		go func() {
			for task := range wp.tasks {
				task()
				wp.wg.Done()
			}
		}()
	}
}

// Submit adds a task to the pool.
func (wp *WorkerPool) Submit(task func()) {
	wp.wg.Add(1)
	wp.tasks <- task
}

// Wait blocks until all tasks are completed.
func (wp *WorkerPool) Wait() {
	wp.wg.Wait()
}

// Close shuts down the worker pool.
func (wp *WorkerPool) Close() {
	close(wp.tasks)
}
