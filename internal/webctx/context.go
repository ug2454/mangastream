// Package webctx holds request-scoped context keys and helpers.
// It has no imports from other internal/web* packages, keeping it
// importable by both middleware and handlers without cycles.
package webctx

import (
	"context"

	"mangastream/internal/domain"
)

type contextKey int

const (
	contextKeyUser      contextKey = iota
	contextKeySession
	contextKeyRequestID
	contextKeyCSRFToken
)

func WithUser(ctx context.Context, u *domain.User) context.Context {
	return context.WithValue(ctx, contextKeyUser, u)
}

func UserFromContext(ctx context.Context) *domain.User {
	u, _ := ctx.Value(contextKeyUser).(*domain.User)
	return u
}

func WithSession(ctx context.Context, s *domain.Session) context.Context {
	return context.WithValue(ctx, contextKeySession, s)
}

func SessionFromContext(ctx context.Context) *domain.Session {
	s, _ := ctx.Value(contextKeySession).(*domain.Session)
	return s
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, contextKeyRequestID, id)
}

func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(contextKeyRequestID).(string)
	return id
}

func WithCSRFToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, contextKeyCSRFToken, token)
}

func CSRFTokenFromContext(ctx context.Context) string {
	t, _ := ctx.Value(contextKeyCSRFToken).(string)
	return t
}
