package auth

import (
	"crypto/subtle"
	"errors"
	"net/http"
)

const csrfCookieName = "ms_csrf"

var ErrCSRFTokenMissing = errors.New("CSRF token missing")
var ErrCSRFTokenInvalid = errors.New("CSRF token invalid")

// InjectCSRFCookie sets a non-HttpOnly cookie containing the session's CSRF token.
// JavaScript can read this to include it in XHR/fetch requests via X-CSRF-Token.
func InjectCSRFCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false, // deliberately readable by JS
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
}

// ValidateCSRF checks the CSRF token on state-changing requests.
// It accepts the token from either the form body field "_csrf" or
// the header "X-CSRF-Token". The expected token comes from the session.
func ValidateCSRF(r *http.Request, sessionToken string) error {
	if sessionToken == "" {
		return ErrCSRFTokenInvalid
	}

	submitted := r.Header.Get("X-CSRF-Token")
	if submitted == "" {
		submitted = r.FormValue("_csrf")
	}
	if submitted == "" {
		return ErrCSRFTokenMissing
	}

	// Constant-time comparison to prevent timing attacks.
	if subtle.ConstantTimeCompare([]byte(submitted), []byte(sessionToken)) != 1 {
		return ErrCSRFTokenInvalid
	}
	return nil
}

// IsSafeMethod reports whether the HTTP method is considered safe
// (i.e., read-only and therefore exempt from CSRF checks).
func IsSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}
