package domain

import "time"

type Role string

const (
	RoleReader     Role = "reader"
	RoleTranslator Role = "translator"
	RolePublisher  Role = "publisher"
	RoleAdmin      Role = "admin"
)

var roleOrder = map[Role]int{
	RoleReader: 0, RoleTranslator: 1,
	RolePublisher: 2, RoleAdmin: 3,
}

// AtLeast reports whether r is at least as privileged as minimum.
func (r Role) AtLeast(minimum Role) bool {
	return roleOrder[r] >= roleOrder[minimum]
}

func (r Role) Valid() bool {
	_, ok := roleOrder[r]
	return ok
}

type UserStatus string

const (
	StatusActive        UserStatus = "active"
	StatusSuspended     UserStatus = "suspended"
	StatusBanned        UserStatus = "banned"
	StatusPendingVerify UserStatus = "pending_verify"
)

type User struct {
	ID            string
	Username      string
	Email         string
	PasswordHash  string
	Role          Role
	Status        UserStatus
	EmailVerified bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastLoginAt   *time.Time
}

func (u *User) IsActive() bool {
	return u.Status == StatusActive || u.Status == StatusPendingVerify
}

func (u *User) CanAccess() bool {
	return u.Status == StatusActive || u.Status == StatusPendingVerify
}

// Session represents an authenticated browser session.
type Session struct {
	ID           string
	UserID       string
	CSRFToken    string
	IPAddress    string
	UserAgent    string
	CreatedAt    time.Time
	ExpiresAt    time.Time
	LastActiveAt time.Time
}

func (s *Session) IsExpired() bool {
	return s.ExpiresAt.Before(time.Now())
}
