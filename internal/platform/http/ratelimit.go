package http

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	redispkg "github.com/promeys/promeys-go/internal/platform/redis"
)

// RateLimitConfig defines rate limit settings for an endpoint.
type RateLimitConfig struct {
	Requests int           // Maximum requests allowed
	Window   time.Duration // Time window for rate limiting
}

// RateLimiter provides Redis-based rate limiting using sliding window.
type RateLimiter struct {
	redis    redis.Cmdable
	limits   map[string]RateLimitConfig
	default_ RateLimitConfig
}

// RateLimiterOption is a functional option for configuring the rate limiter.
type RateLimiterOption func(*RateLimiter)

// WithDefaultLimit sets the default rate limit.
func WithDefaultLimit(requests int, window time.Duration) RateLimiterOption {
	return func(rl *RateLimiter) {
		rl.default_ = RateLimitConfig{Requests: requests, Window: window}
	}
}

// WithEndpointLimit sets a rate limit for a specific endpoint pattern.
func WithEndpointLimit(pattern string, requests int, window time.Duration) RateLimiterOption {
	return func(rl *RateLimiter) {
		rl.limits[pattern] = RateLimitConfig{Requests: requests, Window: window}
	}
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(redis redis.Cmdable, opts ...RateLimiterOption) *RateLimiter {
	rl := &RateLimiter{
		redis:  redis,
		limits: make(map[string]RateLimitConfig),
		default_: RateLimitConfig{
			Requests: 100,
			Window:   time.Minute,
		},
	}

	for _, opt := range opts {
		opt(rl)
	}

	return rl
}

// getLimit returns the rate limit config for a given path.
func (rl *RateLimiter) getLimit(path string) RateLimitConfig {
	if cfg, ok := rl.limits[path]; ok {
		return cfg
	}
	return rl.default_
}

// Allow checks if a request should be allowed based on rate limiting.
// Returns (allowed, remaining, resetTime, error).
func (rl *RateLimiter) Allow(ctx context.Context, key string, path string) (bool, int, time.Time, error) {
	cfg := rl.getLimit(path)
	now := time.Now()
	windowStart := now.Add(-cfg.Window)

	// Redis key must include path: each endpoint has its own limit config (getLimit(path)),
	// but counters must not be shared across paths — otherwise a burst of GETs would
	// consume the refresh/login bucket and POST /auth/refresh would hit 429 incorrectly.
	redisKey := redispkg.Key("ratelimit", key, path)

	// Use a Lua script for atomic operations
	script := redis.NewScript(`
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window_start = tonumber(ARGV[2])
		local max_requests = tonumber(ARGV[3])
		local window_ms = tonumber(ARGV[4])

		-- Remove old entries outside the window
		redis.call('ZREMRANGEBYSCORE', key, '-inf', window_start)

		-- Count current requests in window
		local count = redis.call('ZCARD', key)

		if count < max_requests then
			-- Add new request with current timestamp as score
			redis.call('ZADD', key, now, now .. '-' .. math.random(1000000))
			-- Set expiry on the key
			redis.call('PEXPIRE', key, window_ms)
			return {1, max_requests - count - 1}
		else
			return {0, 0}
		end
	`)

	result, err := script.Run(ctx, rl.redis, []string{redisKey},
		now.UnixMilli(),
		windowStart.UnixMilli(),
		cfg.Requests,
		cfg.Window.Milliseconds(),
	).Slice()
	if err != nil {
		return false, 0, time.Time{}, fmt.Errorf("rate limit check: %w", err)
	}

	allowed := result[0].(int64) == 1
	remaining := int(result[1].(int64))
	resetTime := now.Add(cfg.Window)

	return allowed, remaining, resetTime, nil
}

// RateLimit returns a middleware that applies rate limiting.
// The keyFunc extracts the rate limit key from the request (e.g., IP address or user ID).
func RateLimit(rl *RateLimiter, keyFunc func(*http.Request) string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFunc(r)
			path := r.URL.Path

			allowed, remaining, resetTime, err := rl.Allow(r.Context(), key, path)
			if err != nil {
				// On error, allow the request but log
				next.ServeHTTP(w, r)
				return
			}

			// Set rate limit headers
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime.Unix(), 10))

			if !allowed {
				w.Header().Set("Retry-After", strconv.FormatInt(int64(time.Until(resetTime).Seconds()), 10))
				Error(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests. Please try again later.")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RateLimitGlobal returns a global rate limit middleware using SmartKeyFunc.
// Returns a no-op middleware if rl is nil, making it safe to always include
// in the middleware chain regardless of whether rate limiting is configured.
func RateLimitGlobal(rl *RateLimiter) Middleware {
	if rl == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	return RateLimit(rl, SmartKeyFunc)
}

// SmartKeyFunc selects the best rate limit key for the request.
// For authenticated requests (those with a Bearer token), it uses a hash of
// the token so each session gets its own independent bucket. Falls back to
// IP address for unauthenticated requests (login, register, etc.).
func SmartKeyFunc(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "bearer ") {
		token := authHeader[7:]
		h := sha256.Sum256([]byte(token))
		return "tok:" + hex.EncodeToString(h[:])
	}
	return IPKeyFunc(r)
}

// IPKeyFunc extracts the client IP address for rate limiting.
func IPKeyFunc(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxied requests)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP in the chain
		for i := 0; i < len(xff); i++ {
			if xff[i] == ',' {
				return xff[:i]
			}
		}
		return xff
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	// Strip port if present
	addr := r.RemoteAddr
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i]
		}
	}
	return addr
}
