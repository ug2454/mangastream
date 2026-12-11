package auth

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RateLimiter provides per-key token-bucket rate limiting.
// Keys are typically IP addresses or user IDs.
type RateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*entry
	r        rate.Limit // tokens per second
	b        int        // burst size
	ttl      time.Duration
}

type entry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewRateLimiter creates a limiter that allows r events per second with
// burst b. Keys not seen for ttl are evicted to prevent memory growth.
func NewRateLimiter(r rate.Limit, burst int, ttl time.Duration) *RateLimiter {
	rl := &RateLimiter{
		limiters: make(map[string]*entry),
		r:        r,
		b:        burst,
		ttl:      ttl,
	}
	go rl.cleanup()
	return rl
}

// Allow returns true if the request for key is within the rate limit.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	e, ok := rl.limiters[key]
	if !ok {
		e = &entry{limiter: rate.NewLimiter(rl.r, rl.b)}
		rl.limiters[key] = e
	}
	e.lastSeen = time.Now()
	return e.limiter.Allow()
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.ttl)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		cutoff := time.Now().Add(-rl.ttl)
		for k, e := range rl.limiters {
			if e.lastSeen.Before(cutoff) {
				delete(rl.limiters, k)
			}
		}
		rl.mu.Unlock()
	}
}

// ExtractIP returns the real client IP, stripping the port.
// In production, trust X-Forwarded-For only if behind a known proxy.
func ExtractIP(r *http.Request) string {
	// In development, just use RemoteAddr.
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// Pre-configured limiters for specific endpoints.
var (
	// 5 attempts per 15 minutes per IP (≈ 1 per 3 min on average)
	LoginLimiter = NewRateLimiter(rate.Every(3*time.Minute), 5, 15*time.Minute)

	// 3 registrations per hour per IP
	RegisterLimiter = NewRateLimiter(rate.Every(20*time.Minute), 3, time.Hour)

	// 3 password reset requests per hour per IP
	PasswordResetLimiter = NewRateLimiter(rate.Every(20*time.Minute), 3, time.Hour)

	// 100 requests per minute per authenticated user
	APILimiter = NewRateLimiter(rate.Every(600*time.Millisecond), 100, time.Minute)
)
