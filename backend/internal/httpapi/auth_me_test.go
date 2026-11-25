package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/session"
)

const meTarget = "/api/v1/auth/me"

// newMeRequest builds a GET from the test peer. A non-empty token is sent as
// the session cookie.
func newMeRequest(token string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, meTarget, nil)
	req.Host = testHost
	req.RemoteAddr = testPeer
	if token != "" {
		req.Header.Set("Cookie", session.CookieName+"="+token)
	}
	return req
}

func TestMeWithoutSessionIsUnauthorized(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		token string
		res   *fakeResolver
	}{
		{name: "no cookie", token: "", res: &fakeResolver{}},
		{name: "unknown token", token: "stale", res: &fakeResolver{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(authRouter(tt.res, newFakeSessions()), newMeRequest(tt.token))
			assertRefusedError(t, rec, http.StatusUnauthorized, "unauthenticated", "")
		})
	}
}

func TestMeReturnsTheSessionUser(t *testing.T) {
	t.Parallel()
	alice := session.User{ID: 42, Login: loginUser, Name: "Alice", Surname: "Liddell", IsAdmin: false}
	res := &fakeResolver{users: map[string]session.User{"tok": alice}}

	rec := serve(authRouter(res, newFakeSessions()), newMeRequest("tok"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	var got struct {
		User struct {
			ID      int64  `json:"id"`
			Login   string `json:"login"`
			Name    string `json:"name"`
			Surname string `json:"surname"`
			IsAdmin bool   `json:"isAdmin"`
		} `json:"user"`
	}
	if err := decodeJSONBody(rec, &got); err != nil {
		t.Fatalf("body: %v", err)
	}
	if got.User.ID != 42 || got.User.Login != loginUser || got.User.Name != "Alice" ||
		got.User.Surname != "Liddell" || got.User.IsAdmin {
		t.Fatalf("user = %+v", got.User)
	}
}

// A read is not a data change, so the Origin check does not apply to it.
func TestMeIsNotOriginChecked(t *testing.T) {
	t.Parallel()
	alice := session.User{ID: 42, Login: loginUser, Name: "Alice", Surname: "Liddell"}
	res := &fakeResolver{users: map[string]session.User{"tok": alice}}
	req := newMeRequest("tok")
	req.Header.Set("Origin", "http://evil.test")

	rec := serve(authRouter(res, newFakeSessions()), req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestMeStoreFailureIsInternalError(t *testing.T) {
	t.Parallel()
	res := &fakeResolver{err: errors.New("connection reset by peer")}

	rec := serve(authRouter(res, newFakeSessions()), newMeRequest("tok"))

	assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
}

func TestMeRejectsOtherMethods(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, meTarget, nil)
	req.RemoteAddr = testPeer
	req.Host = testHost

	rec := serve(authRouter(&fakeResolver{}, newFakeSessions()), req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Errorf("Allow = %q, want GET", got)
	}
}

// The refuser writes the envelope for each refusal of the session guard.
func TestAuthRefuserWritesTheEnvelope(t *testing.T) {
	t.Parallel()
	logger, _ := newLogger()
	refuser := authRefuser{logger: logger}
	tests := []struct {
		name   string
		refuse func(w http.ResponseWriter, r *http.Request)
		status int
		code   string
	}{
		{name: "unauthenticated", refuse: refuser.Unauthenticated, status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "forbidden", refuse: refuser.Forbidden, status: http.StatusForbidden, code: "forbidden"},
		{
			name: "failed",
			refuse: func(w http.ResponseWriter, r *http.Request) {
				refuser.Failed(w, r, errors.New("connection reset by peer"))
			},
			status: http.StatusInternalServerError,
			code:   "internal",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			rec.Header().Set(headerRequestID, "req-1")
			tt.refuse(rec, httptest.NewRequest(http.MethodGet, meTarget, nil))

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if e := decodeEnvelope(t, rec); e.Error.Code != tt.code {
				t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
			}
			if strings.Contains(rec.Body.String(), "connection reset") {
				t.Fatalf("internal error text leaked: %q", rec.Body.String())
			}
		})
	}
}

// The guard always puts a user in the context before me runs; without one the
// handler must fail loudly rather than answer with an empty user.
func TestMeWithoutAUserInTheContextIsInternalError(t *testing.T) {
	t.Parallel()
	logger, buf := newLogger()
	rec := httptest.NewRecorder()
	rec.Header().Set(headerRequestID, "req-1")

	meHandler{logger: logger}.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, meTarget, nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if e := decodeEnvelope(t, rec); e.Error.Code != "internal" {
		t.Fatalf("code = %q, want internal", e.Error.Code)
	}
	if !strings.Contains(buf.String(), "me: no user in context") {
		t.Errorf("missing log line: %s", buf.String())
	}
}
