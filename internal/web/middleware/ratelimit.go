package middleware

import (
	"net/http"

	"mangastream/internal/auth"
)

// RateLimit returns a middleware that limits requests using the given limiter,
// keyed by the client's IP address.
func RateLimit(limiter *auth.RateLimiter) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := auth.ExtractIP(r)
			if !limiter.Allow(ip) {
				http.Error(w, "Too many requests — please slow down.", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
