// Package middleware provides composable HTTP middleware.
package middleware

import "net/http"

// Func is the standard middleware signature.
type Func func(http.Handler) http.Handler

// Chain applies middlewares in order: the first in the slice is outermost
// (i.e., executed first on request, last on response).
func Chain(h http.Handler, mws ...Func) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
