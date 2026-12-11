package domain

import "errors"

// Sentinel errors — handlers switch on these to produce the right HTTP status.
var (
	ErrNotFound       = errors.New("not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrConflict       = errors.New("conflict")       // duplicate username/email
	ErrInvalidInput   = errors.New("invalid input")
	ErrExpiredToken   = errors.New("token expired")
	ErrInvalidToken   = errors.New("invalid token")
	ErrRateLimited    = errors.New("rate limited")
	ErrInternal       = errors.New("internal error")
)
