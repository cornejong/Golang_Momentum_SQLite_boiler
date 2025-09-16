package httputil

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"corne.dev/boilerplates/go_momentum/internal/locksmith"
)

var limiterPools map[string]*RateLimiterPool

func init() {
	limiterPools = make(map[string]*RateLimiterPool)
}

func RegisterRateLimiterPool(pool *RateLimiterPool) {
	limiterPools[pool.name] = pool
}

type RateLimiter struct {
	mu         sync.Mutex
	limit      int
	rate       float64
	burst      int
	tokens     float64
	lastRefill time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{}
}

// Allow checks if a request is allowed, updates tokens, and returns quota info.
func (rl *RateLimiter) Allow() (bool, int, time.Time) {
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

func RateLimiterMiddleware(pool string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			pool, ok := limiterPools[pool]
			if !ok {
				slog.Error("[httputil][RateLimiterMiddleware] No pool found by specified name", "name", pool)
				next.ServeHTTP(w, r)
				return
			}

			key := pool.GetKeyForRequest(r)
			limiter := pool.LimiterForKey(key)
			allowed, remaining, resetTime := limiter.Allow()

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limiter.limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime.Unix(), 10))
			w.Header().Set("Retry-After", strconv.FormatInt(resetTime.Unix(), 10))

			if allowed {
				next.ServeHTTP(w, r)
				return
			}

			if pool.options.onDisallow != nil {
				pool.options.onDisallow(key)
			}

			// TODO: return error response
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		})
	}
}

// ###################################################
// #                RateLimiterPool
// ###################################################
type RateLimiterPoolContextKey string
type RateLimiterPool struct {
	name     string
	limiters *locksmith.MutexMap[string, *RateLimiter]
	options  *RateLimiterPoolOptions
}

func NewRateLimiterPool(name string, opts ...RateLimiterPoolOption) *RateLimiterPool {
	return &RateLimiterPool{
		name:     name,
		limiters: &locksmith.MutexMap[string, *RateLimiter]{},
		options:  NewRateLimiterPoolOptions(opts...),
	}
}

func (rlp *RateLimiterPool) LimiterForRequest(r *http.Request) *RateLimiter {
	return rlp.limiters.GetOrGenerate(
		rlp.options.keyGenerator(r),
		func() *RateLimiter {
			return NewRateLimiter()
		},
	)
}

func (rlp *RateLimiterPool) LimiterForKey(key string) *RateLimiter {
	return rlp.limiters.GetOrGenerate(key, func() *RateLimiter { return NewRateLimiter() })
}

func (rlp *RateLimiterPool) GetKeyForRequest(r *http.Request) string {
	return rlp.options.keyGenerator(r)
}

func (rlp *RateLimiterPool) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), RateLimiterPoolContextKey(rlp.name), rlp)))
	})
}

// ###################################################
// #           RateLimiterProviderOptions
// ###################################################

type RateLimiterPoolOption func(*RateLimiterPoolOptions)
type KeyGeneratorFunc func(*http.Request) string
type RateLimiterPoolOptions struct {
	keyGenerator KeyGeneratorFunc
	defaultLimit int
	defaultBurst int
	onDisallow   func(string)
}

func NewRateLimiterPoolOptions(opts ...RateLimiterPoolOption) *RateLimiterPoolOptions {
	options := &RateLimiterPoolOptions{
		keyGenerator: IpBasedKeyGenerator,
		defaultLimit: 60,
		defaultBurst: 5,
		onDisallow:   nil,
	}

	for _, option := range opts {
		option(options)
	}

	return options
}

func WithDefaultLimit(limit int) RateLimiterPoolOption {
	return func(rlpo *RateLimiterPoolOptions) {
		rlpo.defaultLimit = limit
	}
}

func WithDefaultBurst(burst int) RateLimiterPoolOption {
	return func(rlpo *RateLimiterPoolOptions) {
		rlpo.defaultBurst = burst
	}
}

func WithKeyGenerator(keyGenerator KeyGeneratorFunc) RateLimiterPoolOption {
	return func(rlpo *RateLimiterPoolOptions) {
		rlpo.keyGenerator = keyGenerator
	}
}

func OnDisallow(callback func(string)) RateLimiterPoolOption {
	return func(rlpo *RateLimiterPoolOptions) {
		rlpo.onDisallow = callback
	}
}

// ###################################################
// #                 Defaults
// ###################################################

func IpBasedKeyGenerator(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}

	return ""
}
