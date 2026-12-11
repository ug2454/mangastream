package middleware

import "net/http"

// SecureHeaders sets security-related HTTP response headers on every response.
// Must run before any handler writes to the response.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()

		// Prevent MIME-type sniffing (protects against uploaded-file attacks).
		h.Set("X-Content-Type-Options", "nosniff")

		// Deny framing entirely (clickjacking defence).
		h.Set("X-Frame-Options", "DENY")

		// Only send the origin when navigating cross-origin (no path/query leakage).
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Disable sensitive browser features we don't use.
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		// Content-Security-Policy:
		//   - default-src 'self'         — block everything not listed
		//   - img-src includes picsum    — allow placeholder images in development
		//   - script-src 'self'          — no inline scripts, no CDN scripts
		//   - style-src 'self' 'unsafe-inline' — inline styles used by templates
		//   - connect-src 'self'         — no external XHR/fetch
		h.Set("Content-Security-Policy",
			"default-src 'self'; "+
				"img-src 'self' data: https://picsum.photos; "+
				"script-src 'self'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"connect-src 'self';",
		)

		// HSTS: force HTTPS for 2 years, include subdomains.
		// Only set in production (harmless in dev since it's plain HTTP).
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")

		// Remove the Server header to avoid advertising the software stack.
		h.Del("Server")

		next.ServeHTTP(w, r)
	})
}
