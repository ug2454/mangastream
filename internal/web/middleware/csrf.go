package middleware

import (
	"log/slog"
	"net/http"

	"mangastream/internal/auth"
	"mangastream/internal/webctx"
)

// CSRFProtect validates the CSRF token on all state-changing requests.
// Safe methods (GET, HEAD, OPTIONS) are skipped.
// Must run after LoadSession so the session (and its CSRF token) is available.
func CSRFProtect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.IsSafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}

		sess := webctx.SessionFromContext(r.Context())
		if sess == nil {
			// Unauthenticated request — CSRF doesn't apply.
			next.ServeHTTP(w, r)
			return
		}

		if err := auth.ValidateCSRF(r, sess.CSRFToken); err != nil {
			slog.Warn("CSRF validation failed",
				"err", err,
				"path", r.URL.Path,
				"request_id", webctx.RequestIDFromContext(r.Context()),
			)
			http.Error(w, "Invalid or missing CSRF token", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
