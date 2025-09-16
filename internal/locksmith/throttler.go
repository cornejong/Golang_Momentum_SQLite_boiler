package locksmith

import (
	"sync"
	"time"
)

// Throttler limits execution speed by enforcing delays.
type Throttler struct {
	mu       sync.Mutex
	interval time.Duration
	lastTime time.Time
}

// NewThrottler creates a new throttler with a fixed delay.
func NewThrottler(interval time.Duration) *Throttler {
	return &Throttler{
		interval: interval,
		lastTime: time.Now(),
	}
}

// Wait blocks until the next allowed execution time.
func (t *Throttler) Wait() {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	waitTime := t.lastTime.Add(t.interval).Sub(now)
	if waitTime > 0 {
		time.Sleep(waitTime)
	}

	t.lastTime = time.Now()
}
