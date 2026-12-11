package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"mangastream/internal/webctx"
)

const RequestIDHeader = "X-Request-ID"

// RequestID injects a unique ID into the request context and response header.
// All subsequent log lines in the same request carry this ID.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if id == "" {
			b := make([]byte, 8)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set(RequestIDHeader, id)
		ctx := webctx.WithRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
