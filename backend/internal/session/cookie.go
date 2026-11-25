package session

import (
	"net/http"
	"time"
)

// CookieName is the session cookie (REQ-032).
const CookieName = "halufka_session"

// SetCookie sets the session cookie to token. Its Max-Age is the absolute
// lifetime, so the browser never keeps it longer than the server accepts it.
// Secure is always set: browsers accept Secure cookies on http://localhost
// (REQ-032).
func SetCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(AbsoluteLifetime / time.Second),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearCookie expires the session cookie, with the same attributes SetCookie
// uses, so the browser drops it.
func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})
}

// TokenFromRequest returns the session token the request carries. It reports
// false when there is no cookie or the cookie is empty.
func TokenFromRequest(r *http.Request) (string, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return c.Value, true
}
