package middleware

import (
	"log/slog"
	"net/http"

	"mangastream/internal/auth"
	"mangastream/internal/domain"
	"mangastream/internal/store"
	"mangastream/internal/webctx"
)

// LoadSession reads the session cookie, validates it, loads the associated
// user, and puts both on the request context.
// Always calls next — unauthenticated requests get a nil user in context.
func LoadSession(sessions *auth.SessionService, users store.UserStore) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := sessions.Load(r.Context(), r)
			if err != nil {
				slog.Error("load session", "err", err, "request_id", webctx.RequestIDFromContext(r.Context()))
				next.ServeHTTP(w, r)
				return
			}
			if sess == nil {
				next.ServeHTTP(w, r)
				return
			}

			user, err := users.GetByID(r.Context(), sess.UserID)
			if err != nil {
				_ = sessions.Revoke(r.Context(), w, r)
				next.ServeHTTP(w, r)
				return
			}

			// Banned/suspended users are immediately denied regardless of a valid session.
			if !user.CanAccess() {
				_ = sessions.Revoke(r.Context(), w, r)
				http.Error(w, "Your account has been suspended.", http.StatusForbidden)
				return
			}

			auth.InjectCSRFCookie(w, sess.CSRFToken, sessions.IsSecure())

			ctx := r.Context()
			ctx = webctx.WithSession(ctx, sess)
			ctx = webctx.WithUser(ctx, user)
			ctx = webctx.WithCSRFToken(ctx, sess.CSRFToken)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAuth rejects unauthenticated requests with a redirect to /auth/login.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if webctx.UserFromContext(r.Context()) == nil {
			http.Redirect(w, r, "/auth/login?next="+r.URL.RequestURI(), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireRole rejects users below the minimum role.
func RequireRole(minimum domain.Role) Func {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := webctx.UserFromContext(r.Context())
			if user == nil {
				http.Redirect(w, r, "/auth/login?next="+r.URL.RequestURI(), http.StatusSeeOther)
				return
			}
			if !user.Role.AtLeast(minimum) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
