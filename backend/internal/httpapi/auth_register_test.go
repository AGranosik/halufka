package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
)

const (
	registerTarget = "/api/v1/auth/register"
	// testHost is the Host header of the test requests. Their own origin is
	// http://testHost, because the connection is not from a trusted proxy.
	testHost   = "halufka.test"
	testOrigin = "http://halufka.test"
	testPeer   = "192.0.2.10:40000"
	validBody  = `{"login":"alice_01","password":"battery-staple-42","name":"Jose","surname":"Nunez"}`
	msgValid   = "Check the entered details."
	msgRate    = "Too many attempts. Try again later."
	msgLogin   = "This login is already taken"
	msgName    = "This name and surname are already registered"
)

// fakeRegistrar records the registration it receives and returns the
// configured result.
type fakeRegistrar struct {
	calls int
	in    account.Registration
	user  account.User
	err   error
}

func (f *fakeRegistrar) Register(_ context.Context, in account.Registration) (account.User, error) {
	f.calls++
	f.in = in
	return f.user, f.err
}

// fakeLimiter returns the configured decisions and counts the failures it is
// told about.
type fakeLimiter struct {
	allowed   bool
	retry     time.Duration
	checkErr  error
	recordErr error

	checks   int
	failures int
	endpoint ratelimit.Endpoint
	ip       netip.Addr
}

func newFakeLimiter() *fakeLimiter { return &fakeLimiter{allowed: true} }

func (f *fakeLimiter) Check(_ context.Context, endpoint ratelimit.Endpoint, ip netip.Addr) (bool, time.Duration, error) {
	f.checks++
	f.endpoint = endpoint
	f.ip = ip
	return f.allowed, f.retry, f.checkErr
}

func (f *fakeLimiter) RecordFailure(_ context.Context, endpoint ratelimit.Endpoint, _ netip.Addr) error {
	f.failures++
	f.endpoint = endpoint
	return f.recordErr
}

// registerRouter returns the full router with the registration route wired to
// the fakes.
func registerRouter(reg Registrar, lim RateLimiter, trusted netip.Addr) http.Handler {
	return NewRouter(Deps{
		Pinger:       okPinger(),
		Registrar:    reg,
		Limiter:      lim,
		Sessions:     newFakeSessions(),
		TrustedProxy: trusted,
	})
}

// newRegisterRequest builds a registration request from the test peer, with
// the browser's own origin.
func newRegisterRequest(body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, registerTarget, strings.NewReader(body))
	req.Host = testHost
	req.RemoteAddr = testPeer
	req.Header.Set("Origin", testOrigin)
	return req
}

func serve(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// assertRefusedError checks the status and the envelope code, and that every
// response carries no-store.
func assertRefusedError(t *testing.T, rec *httptest.ResponseRecorder, status int, code, message string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %q", rec.Code, status, rec.Body.String())
	}
	e := decodeEnvelope(t, rec)
	if e.Error.Code != code {
		t.Errorf("code = %q, want %q", e.Error.Code, code)
	}
	if message != "" && e.Error.Message != message {
		t.Errorf("message = %q, want %q", e.Error.Message, message)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestRegisterOriginRefusedBeforeAnyCount(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		origin string
	}{
		{name: "missing", origin: ""},
		{name: "other host", origin: "http://evil.test"},
		{name: "other scheme", origin: "https://halufka.test"},
		{name: "other port", origin: "http://halufka.test:8080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reg := &fakeRegistrar{}
			lim := newFakeLimiter()
			req := newRegisterRequest(validBody)
			req.Header.Set("Origin", tt.origin)

			rec := serve(registerRouter(reg, lim, netip.Addr{}), req)

			assertRefusedError(t, rec, http.StatusForbidden, "origin_forbidden", "")
			if lim.checks != 0 || lim.failures != 0 {
				t.Errorf("limiter checks=%d failures=%d, want none", lim.checks, lim.failures)
			}
			if reg.calls != 0 {
				t.Errorf("registrar called %d times", reg.calls)
			}
		})
	}
}

func TestRegisterOriginIsCompared(t *testing.T) {
	t.Parallel()
	req := newRegisterRequest(validBody)
	req.Header.Set("Origin", "HTTP://HALUFKA.TEST")
	reg := &fakeRegistrar{user: account.User{ID: 1}}

	rec := serve(registerRouter(reg, newFakeLimiter(), netip.Addr{}), req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %q", rec.Code, rec.Body.String())
	}
}

func TestRegisterOriginBehindTrustedProxy(t *testing.T) {
	t.Parallel()
	trusted := netip.MustParseAddr("172.28.0.10")
	req := newRegisterRequest(validBody)
	req.RemoteAddr = "172.28.0.10:50000"
	req.Host = "api:8080"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "halufka.lan:3443")
	req.Header.Set("Origin", "https://halufka.lan:3443")
	reg := &fakeRegistrar{user: account.User{ID: 1}}

	rec := serve(registerRouter(reg, newFakeLimiter(), trusted), req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %q", rec.Code, rec.Body.String())
	}
}

func TestRegisterRateLimitedIsNotCounted(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		retry      time.Duration
		wantHeader string
	}{
		{name: "one second", retry: time.Second, wantHeader: "1"},
		{name: "full window", retry: 15 * time.Minute, wantHeader: "900"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reg := &fakeRegistrar{}
			lim := &fakeLimiter{allowed: false, retry: tt.retry}

			rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(validBody))

			assertRefusedError(t, rec, http.StatusTooManyRequests, "rate_limited", msgRate)
			if got := rec.Header().Get("Retry-After"); got != tt.wantHeader {
				t.Errorf("Retry-After = %q, want %q", got, tt.wantHeader)
			}
			if lim.endpoint != ratelimit.Register {
				t.Errorf("endpoint = %q, want %q", lim.endpoint, ratelimit.Register)
			}
			if lim.failures != 0 {
				t.Errorf("refused request was counted %d times", lim.failures)
			}
			if reg.calls != 0 {
				t.Errorf("registrar called %d times for a refused request", reg.calls)
			}
		})
	}
}

func TestRegisterMalformedBodyIsCountedAsValidationFailure(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		body string
	}{
		{
			name: "email field is rejected (AC-001)",
			body: `{"login":"alice_01","password":"battery-staple-42","name":"Jose","surname":"Nunez","email":"a@example.test"}`,
		},
		{
			name: "unknown field",
			body: `{"login":"alice_01","password":"battery-staple-42","name":"Jose","surname":"Nunez","nickname":"x"}`,
		},
		{name: "truncated JSON", body: `{"login":`},
		{name: "not an object", body: `[]`},
		{name: "trailing data after the object", body: validBody + ` {}`},
		{name: "body over 4 KiB", body: `{"login":"` + strings.Repeat("a", 5000) + `"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reg := &fakeRegistrar{}
			lim := newFakeLimiter()

			rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(tt.body))

			assertRefusedError(t, rec, http.StatusBadRequest, "validation_failed", msgValid)
			if lim.failures != 1 {
				t.Errorf("failures = %d, want 1", lim.failures)
			}
			if lim.endpoint != ratelimit.Register {
				t.Errorf("endpoint = %q, want %q", lim.endpoint, ratelimit.Register)
			}
			if reg.calls != 0 {
				t.Errorf("registrar called %d times for a malformed body", reg.calls)
			}
		})
	}
}

func TestRegisterValidationErrorIsCounted(t *testing.T) {
	t.Parallel()
	validation := account.ValidationError{Field: account.FieldLogin, Code: account.CodeLength}
	tests := []struct {
		name string
		err  error
	}{
		{name: "direct", err: validation},
		{name: "wrapped", err: fmt.Errorf("registration: %w", validation)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reg := &fakeRegistrar{err: tt.err}
			lim := newFakeLimiter()

			rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(validBody))

			assertRefusedError(t, rec, http.StatusBadRequest, "validation_failed", msgValid)
			if lim.failures != 1 {
				t.Errorf("failures = %d, want 1", lim.failures)
			}
			if reg.calls != 1 {
				t.Errorf("registrar calls = %d, want 1", reg.calls)
			}
		})
	}
}

func TestRegisterDuplicateIsCounted(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		err     error
		code    string
		message string
	}{
		{name: "login taken", err: account.ErrLoginTaken, code: "login_taken", message: msgLogin},
		{name: "wrapped login taken", err: fmt.Errorf("storing: %w", account.ErrLoginTaken), code: "login_taken", message: msgLogin},
		{name: "name taken", err: account.ErrNameTaken, code: "name_taken", message: msgName},
		{name: "wrapped name taken", err: fmt.Errorf("storing: %w", account.ErrNameTaken), code: "name_taken", message: msgName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			reg := &fakeRegistrar{err: tt.err}
			lim := newFakeLimiter()

			rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(validBody))

			assertRefusedError(t, rec, http.StatusConflict, tt.code, tt.message)
			if lim.failures != 1 {
				t.Errorf("failures = %d, want 1", lim.failures)
			}
		})
	}
}

func TestRegisterUnknownStoreErrorIsInternalAndNotCounted(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{err: errors.New("connection reset by peer")}
	lim := newFakeLimiter()

	rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(validBody))

	assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
	if lim.failures != 0 {
		t.Errorf("failures = %d, want 0", lim.failures)
	}
	if strings.Contains(rec.Body.String(), "connection reset") {
		t.Errorf("internal error leaked to the client: %q", rec.Body.String())
	}
}

func TestRegisterCheckErrorIsInternal(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{}
	lim := &fakeLimiter{allowed: true, checkErr: errors.New("store down")}

	rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(validBody))

	assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
	if reg.calls != 0 {
		t.Errorf("registrar called %d times after a failed check", reg.calls)
	}
}

func TestRegisterFailedCountStillAnswersTheRequest(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{err: account.ErrNameTaken}
	lim := &fakeLimiter{allowed: true, recordErr: errors.New("store down")}
	logger, buf := newLogger()

	h := NewRouter(Deps{
		Pinger:    okPinger(),
		Logger:    logger,
		Registrar: reg,
		Limiter:   lim,
		Sessions:  newFakeSessions(),
	})
	rec := serve(h, newRegisterRequest(validBody))

	assertRefusedError(t, rec, http.StatusConflict, "name_taken", msgName)
	if !strings.Contains(buf.String(), "register: recording failed attempt") {
		t.Errorf("failed count was not logged: %s", buf.String())
	}
}

func TestRegisterSuccessReturns201AndLogsIn(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{user: account.User{
		ID:      7,
		Login:   "alice_01",
		Name:    "José",
		Surname: "Núñez",
	}}
	lim := newFakeLimiter()

	rec := serve(registerRouter(reg, lim, netip.Addr{}), newRegisterRequest(validBody))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %q", rec.Code, rec.Body.String())
	}
	const want = `{"user":{"id":7,"login":"alice_01","name":"José","surname":"Núñez","isAdmin":false}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Fatalf("body = %s\nwant    %s", got, want)
	}
	if got := rec.Header().Get("Content-Type"); got != contentTypeJSON {
		t.Errorf("Content-Type = %q", got)
	}
	assertSessionCookie(t, rec, "session-token")
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if lim.failures != 0 {
		t.Errorf("successful registration was counted %d times", lim.failures)
	}
	wantIn := account.Registration{Login: "alice_01", Password: "battery-staple-42", Name: "Jose", Surname: "Nunez"}
	if reg.in != wantIn {
		t.Errorf("registrar got %+v, want %+v", reg.in, wantIn)
	}
}

func TestRegisterClientAddress(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		trusted string
		peer    string
		realIP  string
		wantIP  string
	}{
		{
			name:   "direct connection ignores X-Real-IP",
			peer:   "203.0.113.5:1",
			realIP: "198.51.100.9",
			wantIP: "203.0.113.5",
		},
		{
			name:    "trusted proxy uses X-Real-IP",
			trusted: "172.28.0.10",
			peer:    "172.28.0.10:5000",
			realIP:  "198.51.100.9",
			wantIP:  "198.51.100.9",
		},
		{
			name:    "trusted proxy without X-Real-IP uses the peer",
			trusted: "172.28.0.10",
			peer:    "172.28.0.10:5000",
			wantIP:  "172.28.0.10",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			trusted := netip.Addr{}
			if tt.trusted != "" {
				trusted = netip.MustParseAddr(tt.trusted)
			}
			req := newRegisterRequest(validBody)
			req.RemoteAddr = tt.peer
			req.Header.Set("X-Forwarded-Proto", "http")
			req.Header.Set("X-Forwarded-Host", testHost)
			if tt.realIP != "" {
				req.Header.Set("X-Real-IP", tt.realIP)
			}
			lim := newFakeLimiter()

			serve(registerRouter(&fakeRegistrar{user: account.User{ID: 1}}, lim, trusted), req)

			if lim.ip != netip.MustParseAddr(tt.wantIP) {
				t.Fatalf("limiter address = %s, want %s", lim.ip, tt.wantIP)
			}
		})
	}
}

func TestRegisterRouteIsWiredOnlyWithDependencies(t *testing.T) {
	t.Parallel()

	t.Run("not mounted without dependencies", func(t *testing.T) {
		t.Parallel()
		rec := serve(NewRouter(Deps{Pinger: okPinger()}), newRegisterRequest(validBody))
		assertRefusedError(t, rec, http.StatusNotFound, "not_found", "")
	})

	t.Run("other methods are refused", func(t *testing.T) {
		t.Parallel()
		h := registerRouter(&fakeRegistrar{}, newFakeLimiter(), netip.Addr{})
		req := httptest.NewRequest(http.MethodGet, registerTarget, nil)
		rec := serve(h, req)
		assertRefusedError(t, rec, http.StatusMethodNotAllowed, "method_not_allowed", "")
		if got := rec.Header().Get("Allow"); got != http.MethodPost {
			t.Errorf("Allow = %q, want POST", got)
		}
	})
}

// A new account is logged in at once: the 201 carries a session cookie for
// the new user (REQ-036).
func TestRegisterLogsTheNewUserIn(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{user: account.User{ID: 9, Login: "alice_01", Name: "Jose", Surname: "Nunez"}}
	sess := newFakeSessions()
	router := NewRouter(Deps{
		Pinger:    okPinger(),
		Registrar: reg,
		Limiter:   newFakeLimiter(),
		Sessions:  sess,
	})

	rec := serve(router, newRegisterRequest(validBody))

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body %q", rec.Code, rec.Body.String())
	}
	if len(sess.created) != 1 || sess.created[0] != 9 {
		t.Fatalf("sessions created = %v, want [9]", sess.created)
	}
	assertSessionCookie(t, rec, "session-token")
}

func TestRegisterRefusedCreatesNoSession(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{err: account.ErrLoginTaken}
	sess := newFakeSessions()
	router := NewRouter(Deps{
		Pinger:    okPinger(),
		Registrar: reg,
		Limiter:   newFakeLimiter(),
		Sessions:  sess,
	})

	rec := serve(router, newRegisterRequest(validBody))

	assertRefusedError(t, rec, http.StatusConflict, "login_taken", msgLogin)
	if len(sess.created) != 0 {
		t.Fatalf("session created for a refused registration: %v", sess.created)
	}
	if rec.Header().Get("Set-Cookie") != "" {
		t.Fatal("cookie set for a refused registration")
	}
}

func TestRegisterSessionFailureIsInternalError(t *testing.T) {
	t.Parallel()
	reg := &fakeRegistrar{user: account.User{ID: 9}}
	sess := &fakeSessions{createErr: errors.New("connection reset by peer")}
	router := NewRouter(Deps{
		Pinger:    okPinger(),
		Registrar: reg,
		Limiter:   newFakeLimiter(),
		Sessions:  sess,
	})

	rec := serve(router, newRegisterRequest(validBody))

	assertRefusedError(t, rec, http.StatusInternalServerError, "internal", "internal error")
	if rec.Header().Get("Set-Cookie") != "" {
		t.Fatal("cookie set when the session could not be created")
	}
}
