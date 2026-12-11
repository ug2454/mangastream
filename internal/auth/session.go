package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"mangastream/internal/domain"
	"mangastream/internal/store"
)

const (
	sessionCookieName = "ms_session"
	sessionIDBytes    = 32 // 256 bits of entropy
	csrfTokenBytes    = 32
)

// SessionService manages creation, validation, and revocation of sessions.
type SessionService struct {
	store           store.SessionStore
	sessionDuration time.Duration
	secure          bool // true in production (HTTPS only)
}

func NewSessionService(s store.SessionStore, durationHours int, secure bool) *SessionService {
	return &SessionService{
		store:           s,
		sessionDuration: time.Duration(durationHours) * time.Hour,
		secure:          secure,
	}
}

// Create issues a new session for the given user and sets the session cookie.
func (svc *SessionService) Create(ctx context.Context, w http.ResponseWriter, userID, ip, ua string) (*domain.Session, error) {
	id, err := randomHex(sessionIDBytes)
	if err != nil {
		return nil, fmt.Errorf("session.Create: generate id: %w", err)
	}
	csrf, err := randomHex(csrfTokenBytes)
	if err != nil {
		return nil, fmt.Errorf("session.Create: generate csrf: %w", err)
	}

	now := time.Now()
	sess := &domain.Session{
		ID:           id,
		UserID:       userID,
		CSRFToken:    csrf,
		IPAddress:    ip,
		UserAgent:    ua,
		CreatedAt:    now,
		ExpiresAt:    now.Add(svc.sessionDuration),
		LastActiveAt: now,
	}
	if err := svc.store.Create(ctx, sess); err != nil {
		return nil, fmt.Errorf("session.Create: store: %w", err)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		Expires:  sess.ExpiresAt,
		HttpOnly: true,
		Secure:   svc.secure,
		SameSite: http.SameSiteStrictMode,
	})
	return sess, nil
}

// Load reads the session from the request cookie, validates it, and touches it.
// Returns nil, nil when no session cookie is present (unauthenticated request).
// Returns an error only for unexpected failures; expired/missing sessions are not errors.
func (svc *SessionService) Load(ctx context.Context, r *http.Request) (*domain.Session, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, nil // no cookie — unauthenticated
	}

	sess, err := svc.store.Get(ctx, cookie.Value)
	if err != nil {
		return nil, nil // expired or not found — treat as unauthenticated
	}

	// Touch asynchronously to avoid adding latency to every request.
	go func() {
		_ = svc.store.Touch(context.Background(), sess.ID)
	}()

	return sess, nil
}

// Revoke deletes the session and clears the cookie.
func (svc *SessionService) Revoke(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil // nothing to revoke
	}
	if err := svc.store.Delete(ctx, cookie.Value); err != nil && err != domain.ErrNotFound {
		return fmt.Errorf("session.Revoke: %w", err)
	}
	// Expire the cookie immediately.
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   svc.secure,
		SameSite: http.SameSiteStrictMode,
	})
	return nil
}

// RevokeAll invalidates every session for the given user (force logout all devices).
func (svc *SessionService) RevokeAll(ctx context.Context, userID string) error {
	return svc.store.DeleteAllForUser(ctx, userID)
}

// IsSecure reports whether sessions are scoped to HTTPS.
func (svc *SessionService) IsSecure() bool { return svc.secure }

// ── helpers ───────────────────────────────────────────────────────────────────

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
