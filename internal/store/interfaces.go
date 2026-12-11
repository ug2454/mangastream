// Package store defines the persistence interfaces.
// Concrete implementations live in store/postgres and store/mock.
// Nothing outside this package imports concrete implementations directly —
// only the interfaces defined here are used by services and handlers.
package store

import (
	"context"

	"mangastream/internal/domain"
)

// MangaStore handles manga and chapter persistence.
type MangaStore interface {
	List(ctx context.Context, filter domain.MangaFilter) ([]domain.Manga, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Manga, error)
	GetChapter(ctx context.Context, mangaSlug, chapterID string) (*domain.Manga, *domain.Chapter, error)
}

// UserStore handles user account persistence.
type UserStore interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	UpdateStatus(ctx context.Context, id string, status domain.UserStatus) error
	UpdateRole(ctx context.Context, id string, role domain.Role) error
	List(ctx context.Context, filter UserFilter) ([]domain.User, int, error)
}

// SessionStore handles session persistence.
type SessionStore interface {
	Create(ctx context.Context, session *domain.Session) error
	Get(ctx context.Context, id string) (*domain.Session, error)
	Touch(ctx context.Context, id string) error // update last_active_at + sliding expiry
	Delete(ctx context.Context, id string) error
	DeleteAllForUser(ctx context.Context, userID string) error
	DeleteExpired(ctx context.Context) (int64, error)
}

// PreferenceStore handles user preference persistence.
type PreferenceStore interface {
	Get(ctx context.Context, userID string) (*domain.UserPreferences, error)
	Upsert(ctx context.Context, userID string, prefs *domain.UserPreferences) error
}

// AuditStore writes admin action logs (append-only).
type AuditStore interface {
	Log(ctx context.Context, entry AuditEntry) error
	List(ctx context.Context, filter AuditFilter) ([]AuditEntry, int, error)
}

// ── Filter types ──────────────────────────────────────────────────────────────

type UserFilter struct {
	Query  string
	Role   domain.Role
	Status domain.UserStatus
	Limit  int
	Offset int
}

type AuditEntry struct {
	ID         string
	ActorID    string
	Action     string
	TargetType string
	TargetID   string
	Metadata   map[string]any
	IPAddress  string
	CreatedAt  string
}

type AuditFilter struct {
	ActorID    string
	Action     string
	TargetType string
	Limit      int
	Offset     int
}
