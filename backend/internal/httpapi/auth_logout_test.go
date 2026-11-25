package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/session"
)

const logoutTarget = "/api/v1/auth/logout"

// fakeResolver knows the tokens in users. err, when set, fails every call.
type fakeResolver struct {
	users map[string]session.User
	err   error
	calls int
}

func (f *fakeResolver) Resolve(_ context.Context, token string) (session.User, error) {
	f.calls++
	if f.err != nil {
		return session.User{}, f.err
	}
	if u, ok := f.users[token]; ok {
		return u, nil
	}
	return session.User{}, session.ErrNoSession
}

// newLogoutRequest builds a logout request from the test peer. A non-empty
// token is sent as the session cookie.
func newLogoutRequest(token string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, logoutTarget, nil)
	req.Host = testHost
	req.RemoteAddr = testPeer
	req.Header.Set("Origin", testOrigin)
	if token != "" {
		req.Header.Set("Cookie", session.CookieName+"="+token)
	}
	return req
}

// authRouter returns the router with the auth routes wired to the fakes.
func authRouter(res session.Resolver, sess Sessions) http.Handler {
	return NewRouter(Deps{
		Pinger:   okPinger(),
		Resolver: res,
		Sessions: sess,
	})
}

func TestLogoutWithoutSessionIsUnauthorized(t *testing.T) {
	t.Parallel()
	res := &fakeResolver{}
	sess := newFakeSessions()

	rec := serve(authRouter(res, sess), newLogoutRequest(""))

	assertRefusedError(t, rec, http.StatusUnauthorized, "unauthenticated", "")
	if res.calls != 0 {
		t.Errorf("resolver consulted %d times for a request without a cookie", res.calls)
	}
	if len(sess.deleted) != 0 {
		t.Errorf("sessions deleted without a session: %v", sess.deleted)
	}
}

func TestLogoutUnknownSessionIsUnauthorized(t *testing.T) {
	t.Parallel()
	sess := newFakeSessions()

	rec := serve(authRouter(&fakeResolver{}, sess), newLogoutRequest("stale-token"))

	assertRefusedError(t, rec, http.StatusUnauthorized, "unauthenticated", "")
	if len(sess.deleted) != 0 {
		t.Errorf("sessions deleted for an unknown token: %v", sess.deleted)
	}
}

// Logout ends only the session the cookie names, so a second device keeps working.
func TestLogoutEndsOnlyItsOwnSession(t *testing.T) {
	t.Parallel()
	alice := session.User{ID: 42, Login: loginUser, Name: "Alice", Surname: "Liddell"}
	res := &fakeResolver{users: map[string]session.User{"tok-laptop": alice, "tok-phone": alice}}
	sess := newFakeSessions()

	rec := serve(authRouter(res, sess), newLogoutRequest("tok-laptop"))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body %q", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 carries a body: %q", rec.Body.String())
	}
	if len(sess.deleted) != 1 || sess.deleted[0] != "tok-laptop" {
		t.Fatalf("deleted = %v, want only [tok-laptop]", sess.deleted)
	}
	cleared := false
	for _, c := range rec.Result().Cookies() {
		if c.Name == session.CookieName && c.MaxAge < 0 && c.Value == "" {
			cleared = true
		}
	}
	if !cleared {
		t.Errorf("cookie not cleared: %v", rec.Header().Values("Set-Cookie"))
	}
}

func TestLogoutStoreFailureIsInternalError(t *testing.T) {
	t.Parallel()
	alice := session.User{ID: 42, Login: loginUser, Name: "Alice", Surname: "Liddell"}
	res := &fakeResolver{users: map[string]session.User{"tok": alice}}
	sess := &fakeSessions{deleteErr: context.DeadlineExceeded}

	rec := serve(authRouter(res, sess), newLogoutRequest("tok"))

	assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
}

// The origin check runs before the session check: a foreign origin is refused
// with 403 whether or not a session exists.
func TestLogoutForeignOriginIsRefusedBeforeTheSessionCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		origin string
	}{
		{name: "missing", origin: ""},
		{name: "other host", origin: "http://evil.test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := &fakeResolver{}
			sess := newFakeSessions()
			req := newLogoutRequest("")
			req.Header.Set("Origin", tt.origin)

			rec := serve(authRouter(res, sess), req)

			assertRefusedError(t, rec, http.StatusForbidden, "origin_forbidden", "")
			if res.calls != 0 || len(sess.deleted) != 0 {
				t.Errorf("resolver calls=%d deletes=%v, want none", res.calls, sess.deleted)
			}
		})
	}
}

func TestLogoutRejectsOtherMethods(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, logoutTarget, nil)
	req.RemoteAddr = testPeer
	req.Host = testHost

	rec := serve(authRouter(&fakeResolver{}, newFakeSessions()), req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want POST", got)
	}
}

// The handler is only reached behind the guard, but when called without a
// cookie it still answers 401 and deletes nothing.
func TestLogoutHandlerWithoutCookieIsUnauthorized(t *testing.T) {
	t.Parallel()
	logger, _ := newLogger()
	sess := newFakeSessions()
	rec := httptest.NewRecorder()
	rec.Header().Set(headerRequestID, "req-1")

	logoutHandler{sessions: sess, logger: logger}.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, logoutTarget, nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if len(sess.deleted) != 0 {
		t.Fatalf("sessions deleted without a cookie: %v", sess.deleted)
	}
}
