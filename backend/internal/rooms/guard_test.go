package rooms_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// allowedOrigin is the Origin that the fake Origin check passes.
const allowedOrigin = "https://app.example.test"

// fakeResolver maps any token to user, or fails with err.
type fakeResolver struct {
	user  session.User
	err   error
	calls int
}

func (f *fakeResolver) Resolve(_ context.Context, _ string) (session.User, error) {
	f.calls++
	return f.user, f.err
}

// fakeRefuser answers each session refusal with a distinct status, so a test
// can tell the refusals apart.
type fakeRefuser struct{}

func (fakeRefuser) Unauthenticated(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
}

func (fakeRefuser) Forbidden(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusForbidden)
}

func (fakeRefuser) Failed(w http.ResponseWriter, _ *http.Request, _ error) {
	w.WriteHeader(http.StatusInternalServerError)
}

// fakeOrigin stands in for the Origin check of httpapi, which the router
// passes to the guard. It passes a request whose Origin is allowedOrigin and
// refuses every other request with 403 without calling the handler.
type fakeOrigin struct {
	calls int
}

func (f *fakeOrigin) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls++
		if r.Header.Get("Origin") != allowedOrigin {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// reached records whether the wrapped handler ran, and the user it saw.
type reached struct {
	ran     bool
	user    session.User
	hasUser bool
}

func (r *reached) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.ran = true
		r.user, r.hasUser = session.UserFrom(req.Context())
		w.WriteHeader(http.StatusOK)
	})
}

// newRequest builds a request with the given Origin header. An empty cookie
// means the request carries no session cookie.
func newRequest(origin, cookie string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/rooms", nil)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if cookie != "" {
		// The attributes match the cookie session.SetCookie writes.
		r.AddCookie(&http.Cookie{
			Name:     session.CookieName,
			Value:    cookie,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})
	}
	return r
}

var (
	member    = session.User{ID: 2, Login: "alice_01", Name: "Alice", Surname: "Liddell"}
	errDBDown = errors.New("connection refused")
)

func TestRequireSession(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		origin       string // sent as the Origin header; a read route does not check it
		cookie       string // empty means no session cookie
		resolveErr   error
		wantStatus   int
		wantResolved int // calls to the session resolver
		wantReached  bool
		wantUser     bool
	}{
		{name: "no cookie is 401", wantStatus: http.StatusUnauthorized},
		{name: "unknown session is 401", cookie: "tok", resolveErr: session.ErrNoSession, wantStatus: http.StatusUnauthorized, wantResolved: 1},
		{name: "store failure is 500", cookie: "tok", resolveErr: errDBDown, wantStatus: http.StatusInternalServerError, wantResolved: 1},
		{name: "valid session passes", cookie: "tok", wantStatus: http.StatusOK, wantResolved: 1, wantReached: true, wantUser: true},
		{name: "no Origin check on a read route", origin: "https://evil.example.test", cookie: "tok", wantStatus: http.StatusOK, wantResolved: 1, wantReached: true, wantUser: true},
		{name: "no Origin and no session is 401", wantStatus: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := &fakeResolver{user: member, err: tt.resolveErr}
			origin := &fakeOrigin{}
			guard := rooms.NewGuard(origin.middleware, session.NewGuard(res, fakeRefuser{}))
			var seen reached
			handler := guard.RequireSession(seen.handler())

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, newRequest(tt.origin, tt.cookie))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if origin.calls != 0 {
				t.Fatalf("origin checks = %d, want 0 on a read route", origin.calls)
			}
			if res.calls != tt.wantResolved {
				t.Fatalf("resolver calls = %d, want %d", res.calls, tt.wantResolved)
			}
			checkReached(t, seen, tt.wantReached, tt.wantUser)
		})
	}
}

// checkReached fails the test when the wrapped handler's run or the user it
// saw differs from what the case expects.
func checkReached(t *testing.T, seen reached, wantRan, wantUser bool) {
	t.Helper()
	if seen.ran != wantRan {
		t.Fatalf("handler reached = %t, want %t", seen.ran, wantRan)
	}
	if seen.hasUser != wantUser {
		t.Fatalf("user in context = %t, want %t", seen.hasUser, wantUser)
	}
	if wantUser && seen.user != member {
		t.Fatalf("user in context = %+v, want %+v", seen.user, member)
	}
}

func TestRequireOriginAndSession(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		origin       string
		cookie       string
		resolveErr   error
		wantStatus   int
		wantOrigin   int // calls to the Origin check
		wantResolved int // calls to the session resolver
		wantReached  bool
		wantUser     bool
	}{
		{name: "missing Origin is 403, session not consulted", cookie: "tok", wantStatus: http.StatusForbidden, wantOrigin: 1},
		{name: "refused Origin is 403, session not consulted", origin: "https://evil.example.test", cookie: "tok", wantStatus: http.StatusForbidden, wantOrigin: 1},
		{name: "Origin refused before a missing session is seen", origin: "https://evil.example.test", wantStatus: http.StatusForbidden, wantOrigin: 1},
		{name: "allowed Origin and no cookie is 401", origin: allowedOrigin, wantStatus: http.StatusUnauthorized, wantOrigin: 1},
		{name: "allowed Origin and unknown session is 401", origin: allowedOrigin, cookie: "tok", resolveErr: session.ErrNoSession, wantStatus: http.StatusUnauthorized, wantOrigin: 1, wantResolved: 1},
		{name: "allowed Origin and store failure is 500", origin: allowedOrigin, cookie: "tok", resolveErr: errDBDown, wantStatus: http.StatusInternalServerError, wantOrigin: 1, wantResolved: 1},
		{name: "allowed Origin and valid session passes", origin: allowedOrigin, cookie: "tok", wantStatus: http.StatusOK, wantOrigin: 1, wantResolved: 1, wantReached: true, wantUser: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := &fakeResolver{user: member, err: tt.resolveErr}
			origin := &fakeOrigin{}
			guard := rooms.NewGuard(origin.middleware, session.NewGuard(res, fakeRefuser{}))
			var seen reached
			handler := guard.RequireOriginAndSession(seen.handler())

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, newRequest(tt.origin, tt.cookie))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if origin.calls != tt.wantOrigin {
				t.Fatalf("origin checks = %d, want %d", origin.calls, tt.wantOrigin)
			}
			if res.calls != tt.wantResolved {
				t.Fatalf("resolver calls = %d, want %d", res.calls, tt.wantResolved)
			}
			checkReached(t, seen, tt.wantReached, tt.wantUser)
		})
	}
}

func TestNewGuardRequiresOriginCheck(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("NewGuard with a nil Origin check did not panic")
		}
	}()
	rooms.NewGuard(nil, session.NewGuard(&fakeResolver{}, fakeRefuser{}))
}
