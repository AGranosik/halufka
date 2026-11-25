package session_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/session"
)

// fakeResolver maps a token to a user, or fails with err.
type fakeResolver struct {
	user  session.User
	err   error
	calls int
	token string
}

func (f *fakeResolver) Resolve(_ context.Context, token string) (session.User, error) {
	f.calls++
	f.token = token
	return f.user, f.err
}

// fakeRefuser answers each refusal with a distinct status, so a test can
// tell the refusals apart.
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

func TestGuardRefusals(t *testing.T) {
	t.Parallel()
	admin := session.User{ID: 1, Login: "root_admin", Name: "Ada", Surname: "Admin", IsAdmin: true}
	member := session.User{ID: 2, Login: "alice_01", Name: "Alice", Surname: "Liddell"}
	dbDown := errors.New("connection refused")

	tests := []struct {
		name       string
		route      string // "user" or "admin"
		cookie     string // empty means no cookie is sent
		resolved   session.User
		resolveErr error
		wantStatus int
		wantCalled bool // resolver consulted
	}{
		{name: "user: no cookie", route: "user", wantStatus: http.StatusUnauthorized},
		{name: "user: unknown token", route: "user", cookie: "x", resolveErr: session.ErrNoSession, wantStatus: http.StatusUnauthorized, wantCalled: true},
		{name: "user: valid session", route: "user", cookie: "x", resolved: member, wantStatus: http.StatusOK, wantCalled: true},
		{name: "user: store failure", route: "user", cookie: "x", resolveErr: dbDown, wantStatus: http.StatusInternalServerError, wantCalled: true},
		{name: "admin: no cookie", route: "admin", wantStatus: http.StatusUnauthorized},
		{name: "admin: unknown token", route: "admin", cookie: "x", resolveErr: session.ErrNoSession, wantStatus: http.StatusUnauthorized, wantCalled: true},
		{name: "admin: logged-in non-admin", route: "admin", cookie: "x", resolved: member, wantStatus: http.StatusForbidden, wantCalled: true},
		{name: "admin: admin passes", route: "admin", cookie: "x", resolved: admin, wantStatus: http.StatusOK, wantCalled: true},
		{name: "admin: store failure", route: "admin", cookie: "x", resolveErr: dbDown, wantStatus: http.StatusInternalServerError, wantCalled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := &fakeResolver{user: tt.resolved, err: tt.resolveErr}
			guard := session.NewGuard(res, fakeRefuser{})
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
			handler := guard.RequireUser(next)
			if tt.route == "admin" {
				handler = guard.RequireAdmin(next)
			}

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookie != "" {
				req.Header.Set("Cookie", session.CookieName+"="+tt.cookie)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if called := res.calls > 0; called != tt.wantCalled {
				t.Fatalf("resolver consulted = %v, want %v", called, tt.wantCalled)
			}
			if tt.cookie != "" && res.token != tt.cookie {
				t.Fatalf("resolver got token %q, want %q", res.token, tt.cookie)
			}
		})
	}
}

func TestRequireUserPutsTheUserInTheContext(t *testing.T) {
	t.Parallel()
	want := session.User{ID: 7, Login: "alice_01", Name: "Alice", Surname: "Liddell"}
	guard := session.NewGuard(&fakeResolver{user: want}, fakeRefuser{})
	var got session.User
	var ok bool
	handler := guard.RequireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = session.UserFrom(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Cookie", session.CookieName+"="+"x")
	handler.ServeHTTP(httptest.NewRecorder(), req)

	if !ok || got != want {
		t.Fatalf("UserFrom = (%+v, %v), want (%+v, true)", got, ok, want)
	}
}

func TestUserFromEmptyContext(t *testing.T) {
	t.Parallel()
	if _, ok := session.UserFrom(context.Background()); ok {
		t.Fatal("UserFrom on a plain context reported a user")
	}
}
