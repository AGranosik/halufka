package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/session"
)

const (
	loginTarget = "/api/v1/auth/login"
	loginUser   = "alice_01"
	rightPass   = "battery-staple-42"
	wrongPass   = "wrong-password-1"
	msgLoginBad = "The details you entered do not match."
)

// fakeCredentials returns the configured credential, or err.
type fakeCredentials struct {
	cred   session.Credential
	err    error
	calls  int
	logins []string
}

func (f *fakeCredentials) CredentialByLogin(_ context.Context, login string) (session.Credential, error) {
	f.calls++
	f.logins = append(f.logins, login)
	return f.cred, f.err
}

// fakeSessions hands out a fixed token and records what it was asked to do.
type fakeSessions struct {
	token     string
	createErr error
	deleteErr error
	created   []int64
	deleted   []string
}

func newFakeSessions() *fakeSessions { return &fakeSessions{token: "session-token"} }

func (f *fakeSessions) Create(_ context.Context, userID int64) (string, error) {
	f.created = append(f.created, userID)
	return f.token, f.createErr
}

func (f *fakeSessions) CreateForLogin(ctx context.Context, userID int64, _ string) (string, error) {
	return f.Create(ctx, userID)
}

func (f *fakeSessions) Delete(_ context.Context, token string) error {
	f.deleted = append(f.deleted, token)
	return f.deleteErr
}

// mustHash returns the Argon2id hash of plain under the production policy.
func mustHash(t *testing.T, plain string) string {
	t.Helper()
	h, err := password.Hash(plain)
	if err != nil {
		t.Fatalf("password.Hash: %v", err)
	}
	return h
}

// aliceCredential is the active account alice_01 with password rightPass.
func aliceCredential(t *testing.T) session.Credential {
	t.Helper()
	return session.Credential{
		User:         session.User{ID: 42, Login: loginUser, Name: "Alice", Surname: "Liddell"},
		Active:       true,
		PasswordHash: mustHash(t, rightPass),
	}
}

// loginRouter returns the full router with the login route wired to the fakes.
func loginRouter(c Credentials, s Sessions, lim RateLimiter, trusted netip.Addr) http.Handler {
	return NewRouter(Deps{
		Pinger:       okPinger(),
		Credentials:  c,
		Sessions:     s,
		Limiter:      lim,
		TrustedProxy: trusted,
	})
}

// newLoginRequest builds a login request from the test peer, with the
// browser's own origin.
func newLoginRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, loginTarget, strings.NewReader(body))
	req.Host = testHost
	req.RemoteAddr = testPeer
	req.Header.Set("Origin", testOrigin)
	return req
}

func TestDummyHashParsesUnderThePolicy(t *testing.T) {
	t.Parallel()
	ok, err := password.Verify("any password at all", dummyHash)
	if err != nil {
		t.Fatalf("Verify(dummyHash): %v; the unknown-login path would skip the Argon2id work", err)
	}
	if ok {
		t.Fatal("dummy hash matched a password")
	}
}

func TestLoginOriginRefusedBeforeAnyCount(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		origin string
	}{
		{name: "missing", origin: ""},
		{name: "other host", origin: "http://evil.test"},
		{name: "other scheme", origin: "https://halufka.test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			creds := &fakeCredentials{cred: aliceCredential(t)}
			lim := newFakeLimiter()
			req := newLoginRequest(`{"login":"alice_01","password":"` + wrongPass + `"}`)
			req.Header.Set("Origin", tt.origin)

			rec := serve(loginRouter(creds, newFakeSessions(), lim, netip.Addr{}), req)

			assertRefusedError(t, rec, http.StatusForbidden, "origin_forbidden", "")
			if lim.checks != 0 || lim.failures != 0 {
				t.Errorf("limiter checks=%d failures=%d, want none", lim.checks, lim.failures)
			}
			if creds.calls != 0 {
				t.Errorf("credentials looked up %d times", creds.calls)
			}
		})
	}
}

func TestLoginRateLimitedIsRefusedAndNotCounted(t *testing.T) {
	t.Parallel()
	creds := &fakeCredentials{cred: aliceCredential(t)}
	lim := newFakeLimiter()
	lim.allowed = false
	lim.retry = 90 * time.Second

	rec := serve(loginRouter(creds, newFakeSessions(), lim, netip.Addr{}),
		newLoginRequest(`{"login":"alice_01","password":"`+rightPass+`"}`))

	assertRefusedError(t, rec, http.StatusTooManyRequests, "rate_limited", msgRate)
	if got := rec.Header().Get("Retry-After"); got != "90" {
		t.Errorf("Retry-After = %q, want 90", got)
	}
	if lim.endpoint != ratelimit.Login {
		t.Errorf("checked endpoint %q, want %q", lim.endpoint, ratelimit.Login)
	}
	if lim.failures != 0 {
		t.Errorf("refused attempt was counted %d times", lim.failures)
	}
	if creds.calls != 0 {
		t.Errorf("credentials looked up %d times while refused", creds.calls)
	}
}

// Every failed attempt is counted and answers with the same 401 body.
func TestLoginFailuresAreCountedWithTheSameBody(t *testing.T) {
	t.Parallel()
	deleted := aliceCredential(t)
	deleted.Active = false
	wrong := aliceCredential(t)

	tests := []struct {
		name     string
		body     string
		cred     session.Credential
		credErr  error
		wantLook bool
	}{
		{name: "malformed JSON", body: `{"login":`},
		{name: "unknown field", body: `{"login":"alice_01","password":"` + rightPass + `","role":"admin"}`},
		{name: "trailing data", body: `{"login":"alice_01","password":"` + rightPass + `"} {}`},
		{name: "body over 4 KiB", body: `{"login":"` + strings.Repeat("a", 5000) + `"}`},
		{name: "unknown login", body: `{"login":"nobody_99","password":"` + rightPass + `"}`, credErr: session.ErrUnknownLogin, wantLook: true},
		{name: "wrong password", body: `{"login":"alice_01","password":"` + wrongPass + `"}`, cred: wrong, wantLook: true},
		{name: "deleted user with the right password", body: `{"login":"alice_01","password":"` + rightPass + `"}`, cred: deleted, wantLook: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			creds := &fakeCredentials{cred: tt.cred, err: tt.credErr}
			sess := newFakeSessions()
			lim := newFakeLimiter()

			rec := serve(loginRouter(creds, sess, lim, netip.Addr{}), newLoginRequest(tt.body))

			assertRefusedError(t, rec, http.StatusUnauthorized, "invalid_credentials", msgLoginBad)
			if lim.failures != 1 || lim.endpoint != ratelimit.Login {
				t.Errorf("failures = %d on %q, want 1 on login", lim.failures, lim.endpoint)
			}
			if len(sess.created) != 0 {
				t.Errorf("session created for a failed login")
			}
			if rec.Header().Get("Set-Cookie") != "" {
				t.Errorf("cookie set for a failed login")
			}
			if (creds.calls > 0) != tt.wantLook {
				t.Errorf("credentials looked up = %v, want %v", creds.calls > 0, tt.wantLook)
			}
		})
	}
}

// AC-008: an unknown login and a wrong password give byte-identical bodies
// (the request id is fixed, so the envelope is the only thing compared).
func TestLoginUnknownLoginAndWrongPasswordBodiesAreIdentical(t *testing.T) {
	t.Parallel()
	unknown := &fakeCredentials{err: session.ErrUnknownLogin}
	wrong := &fakeCredentials{cred: aliceCredential(t)}
	body := `{"login":"alice_01","password":"` + wrongPass + `"}`

	bodies := make([]string, 0, 2)
	for _, creds := range []*fakeCredentials{unknown, wrong} {
		req := newLoginRequest(body)
		req.Header.Set(headerRequestID, "fixed-request-id")
		rec := serve(loginRouter(creds, newFakeSessions(), newFakeLimiter(), netip.Addr{}), req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
		bodies = append(bodies, rec.Body.String())
	}
	if bodies[0] != bodies[1] {
		t.Fatalf("unknown login body %q differs from wrong password body %q", bodies[0], bodies[1])
	}
}

func TestLoginSuccessSetsTheCookieAndIsNotCounted(t *testing.T) {
	t.Parallel()
	sess := newFakeSessions()
	lim := newFakeLimiter()

	rec := serve(loginRouter(&fakeCredentials{cred: aliceCredential(t)}, sess, lim, netip.Addr{}),
		newLoginRequest(`{"login":"alice_01","password":"`+rightPass+`"}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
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
	want := got.User.ID == 42 && got.User.Login == loginUser && got.User.Name == "Alice" &&
		got.User.Surname == "Liddell" && !got.User.IsAdmin
	if !want {
		t.Fatalf("user body = %+v", got.User)
	}
	if len(sess.created) != 1 || sess.created[0] != 42 {
		t.Fatalf("sessions created = %v, want [42]", sess.created)
	}
	assertSessionCookie(t, rec, "session-token")
	if lim.failures != 0 {
		t.Errorf("successful login was counted %d times", lim.failures)
	}
}

func TestLoginInternalErrorsAreNotCounted(t *testing.T) {
	t.Parallel()
	garbageHash := aliceCredential(t)
	garbageHash.PasswordHash = "not-an-argon2id-hash"
	tests := []struct {
		name     string
		creds    *fakeCredentials
		sessions *fakeSessions
	}{
		{
			name:     "credential lookup fails",
			creds:    &fakeCredentials{err: errors.New("connection reset by peer")},
			sessions: newFakeSessions(),
		},
		{
			name:     "stored hash is unreadable",
			creds:    &fakeCredentials{cred: garbageHash},
			sessions: newFakeSessions(),
		},
		{
			name:     "session cannot be created",
			creds:    &fakeCredentials{cred: aliceCredential(t)},
			sessions: &fakeSessions{createErr: errors.New("connection reset by peer")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lim := newFakeLimiter()
			rec := serve(loginRouter(tt.creds, tt.sessions, lim, netip.Addr{}),
				newLoginRequest(`{"login":"alice_01","password":"`+rightPass+`"}`))

			assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
			if lim.failures != 0 {
				t.Errorf("server error counted as a failed login %d times", lim.failures)
			}
			if rec.Header().Get("Set-Cookie") != "" {
				t.Errorf("cookie set on a server error")
			}
		})
	}
}

// decodeJSONBody decodes the recorded body into v.
func decodeJSONBody(rec *httptest.ResponseRecorder, v any) error {
	return json.Unmarshal(rec.Body.Bytes(), v)
}

// assertSessionCookie checks that rec sets halufka_session to token with the
// attributes of REQ-032: HttpOnly, Secure, SameSite=Lax, Path=/, and a
// Max-Age no longer than the 30-day absolute lifetime.
func assertSessionCookie(t *testing.T, rec *httptest.ResponseRecorder, token string) {
	t.Helper()
	var c *http.Cookie
	for _, sc := range rec.Result().Cookies() {
		if sc.Name == session.CookieName {
			c = sc
		}
	}
	if c == nil {
		t.Fatalf("no %s cookie in %v", session.CookieName, rec.Header().Values("Set-Cookie"))
	}
	if c.Value != token {
		t.Errorf("cookie value = %q, want %q", c.Value, token)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("cookie attributes = %+v; want HttpOnly, Secure, SameSite=Lax, Path=/", c)
	}
	if c.MaxAge <= 0 || time.Duration(c.MaxAge)*time.Second > session.AbsoluteLifetime {
		t.Errorf("cookie Max-Age = %d, want within (0, 30 days]", c.MaxAge)
	}
}

// A failed rate-limit check is a server fault: the attempt is not refused as
// a wrong password, and no credential is read.
func TestLoginRateLimitCheckFailureIsInternal(t *testing.T) {
	t.Parallel()
	creds := &fakeCredentials{cred: aliceCredential(t)}
	lim := newFakeLimiter()
	lim.checkErr = errors.New("store down")

	rec := serve(loginRouter(creds, newFakeSessions(), lim, netip.Addr{}),
		newLoginRequest(`{"login":"alice_01","password":"`+rightPass+`"}`))

	assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
	if creds.calls != 0 || lim.failures != 0 {
		t.Errorf("credentials=%d failures=%d, want none", creds.calls, lim.failures)
	}
}

// A failure that cannot be counted is logged, and the visitor still gets the
// one 401 body.
func TestLoginCountingErrorStillAnswers401AndIsLogged(t *testing.T) {
	t.Parallel()
	lim := newFakeLimiter()
	lim.recordErr = errors.New("store down")
	logger, buf := newLogger()
	router := NewRouter(Deps{
		Pinger:      okPinger(),
		Logger:      logger,
		Credentials: &fakeCredentials{err: session.ErrUnknownLogin},
		Sessions:    newFakeSessions(),
		Limiter:     lim,
	})

	rec := serve(router, newLoginRequest(`{"login":"nobody_99","password":"`+wrongPass+`"}`))

	assertRefusedError(t, rec, http.StatusUnauthorized, "invalid_credentials", msgLoginFailed)
	if !strings.Contains(buf.String(), "login: recording failed attempt") {
		t.Errorf("counting failure not logged: %s", buf.String())
	}
}
