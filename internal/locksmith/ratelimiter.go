package locksmith

import (
	"sync"
	"time"
)

// RateLimiter controls the rate of operations.
type RateLimiter struct {
	mu         sync.Mutex
	tokens     int
	capacity   int
	interval   time.Duration
	lastRefill time.Time
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(rate int, per time.Duration) *RateLimiter {
	return &RateLimiter{
		tokens:     rate,
		capacity:   rate,
		interval:   per,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request can proceed.
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)
	if elapsed > rl.interval {
		rl.tokens = rl.capacity
		rl.lastRefill = now
	}

	if rl.tokens > 0 {
		rl.tokens--
		return true
	}
	return false
}
