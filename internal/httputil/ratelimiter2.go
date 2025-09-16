package httputil

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimiter controls request limits using a token bucket algorithm.
type RateLimiter2 struct {
	mu         sync.Mutex
	rate       float64
	burst      int
	tokens     float64
	lastRefill time.Time
}

// NewRateLimiter creates a new RateLimiter.
func NewRateLimiter2(rate float64, burst int) *RateLimiter {
	return &RateLimiter{
		rate:       rate,
		burst:      burst,
		tokens:     float64(burst),
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed, updates tokens, and returns quota info.
func (rl *RateLimiter2) Allow() (bool, int, time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastRefill).Seconds()
	rl.tokens += elapsed * rl.rate
	if rl.tokens > float64(rl.burst) {
		rl.tokens = float64(rl.burst)
	}
	rl.lastRefill = now

	resetTime := now.Add(time.Duration((1 / rl.rate) * float64(time.Second))) // Estimate next refill

	if rl.tokens < 1 {
		return false, 0, resetTime
	}
	rl.tokens--
	return true, int(rl.tokens), resetTime
}

// LimiterStore manages rate limiters for different clients.
type LimiterStore struct {
	mu       sync.Mutex
	limiters map[string]*RateLimiter
	rate     float64
	burst    int
}

// NewLimiterStore creates a store with default rate and burst.
func NewLimiterStore(rate float64, burst int) *LimiterStore {
	return &LimiterStore{
		limiters: make(map[string]*RateLimiter),
		rate:     rate,
		burst:    burst,
	}
}

// GetLimiter retrieves or creates a limiter for a client.
func (ls *LimiterStore) GetLimiter(key string) *RateLimiter {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if limiter, exists := ls.limiters[key]; exists {
		return limiter
	}
	limiter := NewRateLimiter2(ls.rate, ls.burst)
	ls.limiters[key] = limiter
	return limiter
}

// MiddlewareOptions stores functional options for RateLimitMiddleware.
type MiddlewareOptions struct {
	keyFunc        func(*http.Request) string
	responseFunc   func(http.ResponseWriter, *http.Request)
	disableHeaders bool
}

// NewMiddlewareOptions returns default middleware options.
func NewMiddlewareOptions() *MiddlewareOptions {
	return &MiddlewareOptions{
		keyFunc:        defaultKeyFunc,
		responseFunc:   defaultResponseFunc,
		disableHeaders: false,
	}
}

// MiddlewareOption is a functional option for RateLimitMiddleware.
type MiddlewareOption func(*MiddlewareOptions)

// WithKeyGenerator sets a custom function to generate the client key.
// func WithKeyGenerator(f func(*http.Request) string) MiddlewareOption {
// 	return func(opts *MiddlewareOptions) {
// 		opts.keyFunc = f
// 	}
// }

// WithResponseGenerator sets a custom response function when rate limited.
func WithResponseGenerator(f func(http.ResponseWriter, *http.Request)) MiddlewareOption {
	return func(opts *MiddlewareOptions) {
		opts.responseFunc = f
	}
}

// WithoutHeaders disables sending rate limit headers in responses.
func WithoutHeaders() MiddlewareOption {
	return func(opts *MiddlewareOptions) {
		opts.disableHeaders = true
	}
}

// RateLimitMiddleware applies rate limiting with functional options.
func RateLimitMiddleware(store *LimiterStore, options ...MiddlewareOption) func(http.Handler) http.Handler {
	opts := NewMiddlewareOptions()
	for _, opt := range options {
		opt(opts)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := opts.keyFunc(r)
			limiter := store.GetLimiter(key)

			allowed, remaining, resetTime := limiter.Allow()

			if !opts.disableHeaders {
				w.Header().Set("X-RateLimit-Limit", strconv.Itoa(store.burst))
				w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
				w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime.Unix(), 10))
			}

			if !allowed {
				opts.responseFunc(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// DefaultKeyFunc extracts the client's IP address.
func defaultKeyFunc(r *http.Request) string {
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx] // Remove port
	}
	return ip
}

// Default settings.
func defaultResponseFunc(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
}
