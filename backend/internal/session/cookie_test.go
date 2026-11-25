package session_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/session"
)

// findCookie returns the Set-Cookie named session.CookieName from rec.
func findCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == session.CookieName {
			return c
		}
	}
	t.Fatalf("no %s Set-Cookie in %v", session.CookieName, rec.Header().Values("Set-Cookie"))
	return nil
}

func TestSetCookieAttributes(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()

	session.SetCookie(rec, "token-value")

	c := findCookie(t, rec)
	if c.Name != "halufka_session" {
		t.Errorf("name = %q, want halufka_session", c.Name)
	}
	if c.Value != "token-value" {
		t.Errorf("value = %q, want token-value", c.Value)
	}
	if !c.HttpOnly {
		t.Error("HttpOnly is not set")
	}
	if !c.Secure {
		t.Error("Secure is not set")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", c.SameSite)
	}
	if c.Path != "/" {
		t.Errorf("Path = %q, want /", c.Path)
	}
	if c.Domain != "" {
		t.Errorf("Domain = %q, want none", c.Domain)
	}
	if got := time.Duration(c.MaxAge) * time.Second; got <= 0 || got > session.AbsoluteLifetime {
		t.Errorf("Max-Age = %v, want within (0, 30 days]", got)
	}
}

func TestClearCookieExpiresTheSameCookie(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()

	session.ClearCookie(rec)

	c := findCookie(t, rec)
	if c.Value != "" {
		t.Errorf("value = %q, want empty", c.Value)
	}
	if c.MaxAge >= 0 {
		t.Errorf("Max-Age = %d, want an expiring value (negative after parsing)", c.MaxAge)
	}
	if !c.Expires.IsZero() && c.Expires.After(time.Now()) {
		t.Errorf("Expires = %v, want a time in the past", c.Expires)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("attributes differ from the set cookie: %+v", c)
	}
}

func TestTokenFromRequest(t *testing.T) {
	t.Parallel()
	// header is the request's Cookie header; empty means no header is sent.
	tests := []struct {
		name   string
		header string
		want   string
		wantOK bool
	}{
		{name: "no cookie", header: "", want: "", wantOK: false},
		{name: "empty value", header: session.CookieName + "=", want: "", wantOK: false},
		{name: "other cookie only", header: "other=x", want: "", wantOK: false},
		{name: "session cookie", header: session.CookieName + "=abc", want: "abc", wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				r.Header.Set("Cookie", tt.header)
			}
			got, ok := session.TokenFromRequest(r)
			if got != tt.want || ok != tt.wantOK {
				t.Fatalf("TokenFromRequest = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
