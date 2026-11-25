//go:build integration

package session_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/httpapi"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/session"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// testHash is a well-formed Argon2id encoding. The store never verifies it,
// so these tests do not pay for Argon2id.
const testHash = "$argon2id$v=19$m=19456,t=2,p=1$U84iW2jnC/qWyBvK9DZI3A$JCo422OeGAy76FBNGSp171v6D7869ClvupWitsxLGzI"

const (
	testPassword = "battery-staple-42"
	aliceLogin   = "alice_01"
	testHost     = "halufka.test"
)

// fakeClock is a settable clock for the store. Tests run it from one goroutine.
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

func startOfTime() time.Time {
	return time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
}

// fixedClock returns a clock that always reads t.
func fixedClock(t time.Time) func() time.Time {
	return func() time.Time { return t }
}

// migratedPool returns a pool on a fresh database with every migration applied.
func migratedPool(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.NewPool(t, 2)
	m, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return pool
}

// insertUser creates a user with the given hash and returns its id.
func insertUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool, login, name, surname, hash string, admin bool) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(ctx,
		`INSERT INTO users (login, password_hash, name, surname, is_admin) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		login, hash, name, surname, admin).Scan(&id)
	if err != nil {
		t.Fatalf("inserting user %q: %v", login, err)
	}
	return id
}

func deleteUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id int64) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`, id); err != nil {
		t.Fatalf("deleting user %d: %v", id, err)
	}
}

// sessionCount returns the rows in sessions for a user.
func sessionCount(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userID int64) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE user_id = $1`, userID).Scan(&n); err != nil {
		t.Fatalf("counting sessions: %v", err)
	}
	return n
}

// lastSeen returns the last_seen_at of the one session of a user.
func lastSeen(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userID int64) time.Time {
	t.Helper()
	var at time.Time
	if err := pool.QueryRow(ctx, `SELECT last_seen_at FROM sessions WHERE user_id = $1`, userID).Scan(&at); err != nil {
		t.Fatalf("reading last_seen_at: %v", err)
	}
	return at
}

func TestResolveFindsTheSessionAndMovesLastSeenForward(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	clk := &fakeClock{t: startOfTime()}
	store := session.NewPostgresStore(pool, clk.Now)
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)

	token, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	clk.t = startOfTime().Add(time.Hour)
	user, err := store.Resolve(ctx, token)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	if user.ID != uid || user.Login != aliceLogin || user.Name != "Alice" || user.Surname != "Liddell" || user.IsAdmin {
		t.Fatalf("Resolve user = %+v", user)
	}
	if got := lastSeen(ctx, t, pool, uid); !got.Equal(startOfTime().Add(time.Hour)) {
		t.Fatalf("last_seen_at = %v, want one hour after creation", got)
	}
}

// AC-024: 7 days without a request ends the session. The row stays until
// the sweeper deletes it.
func TestIdleExpiredSessionIsRefusedAndSwept(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	clk := &fakeClock{t: startOfTime()}
	store := session.NewPostgresStore(pool, clk.Now)
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	token, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	clk.t = startOfTime().Add(session.IdleTimeout)
	if _, err := store.Resolve(ctx, token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("Resolve after 7 idle days = %v, want ErrNoSession", err)
	}
	if n := sessionCount(ctx, t, pool, uid); n != 1 {
		t.Fatalf("rows before sweep = %d, want 1", n)
	}
	removed, err := store.DeleteExpired(ctx)
	if err != nil || removed != 1 {
		t.Fatalf("DeleteExpired = (%d, %v), want (1, nil)", removed, err)
	}
	if n := sessionCount(ctx, t, pool, uid); n != 0 {
		t.Fatalf("rows after sweep = %d, want 0", n)
	}
}

// AC-024: the 30-day limit ends a session that is used every 6 days.
func TestAbsoluteExpiredSessionIsRefusedEvenWhileActive(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	clk := &fakeClock{t: startOfTime()}
	store := session.NewPostgresStore(pool, clk.Now)
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	token, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	for _, days := range []int{6, 12, 18, 24} {
		clk.t = startOfTime().Add(time.Duration(days) * 24 * time.Hour)
		if _, err := store.Resolve(ctx, token); err != nil {
			t.Fatalf("Resolve on day %d: %v", days, err)
		}
	}
	clk.t = startOfTime().Add(session.AbsoluteLifetime)
	if _, err := store.Resolve(ctx, token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("Resolve on day 30 = %v, want ErrNoSession", err)
	}
	if removed, err := store.DeleteExpired(ctx); err != nil || removed != 1 {
		t.Fatalf("DeleteExpired = (%d, %v), want (1, nil)", removed, err)
	}
}

func TestDeletedUserSessionIsRefused(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	clk := &fakeClock{t: startOfTime()}
	store := session.NewPostgresStore(pool, clk.Now)
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	token, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	deleteUser(ctx, t, pool, uid)

	if _, err := store.Resolve(ctx, token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("Resolve for a deleted user = %v, want ErrNoSession", err)
	}
}

// AC-009: logout deletes only the session it names.
func TestDeleteEndsOnlyItsOwnSession(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	store := session.NewPostgresStore(pool, fixedClock(startOfTime()))
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	laptop, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create laptop: %v", err)
	}
	phone, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create phone: %v", err)
	}

	if err := store.Delete(ctx, laptop); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := store.Resolve(ctx, laptop); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("ended session Resolve = %v, want ErrNoSession", err)
	}
	if _, err := store.Resolve(ctx, phone); err != nil {
		t.Fatalf("other session Resolve = %v, want success", err)
	}
	if n := sessionCount(ctx, t, pool, uid); n != 1 {
		t.Fatalf("rows = %d, want 1", n)
	}
}

func TestDeleteUserSessionsRemovesOnlyThatUsersRows(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	store := session.NewPostgresStore(pool, fixedClock(startOfTime()))
	first := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	second := insertUser(ctx, t, pool, "bob_0002", "Bob", "Smith", testHash, false)
	for range 2 {
		if _, err := store.Create(ctx, first); err != nil {
			t.Fatalf("Create first: %v", err)
		}
	}
	otherToken, err := store.Create(ctx, second)
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}

	n, err := store.DeleteUserSessions(ctx, first)
	if err != nil || n != 2 {
		t.Fatalf("DeleteUserSessions = (%d, %v), want (2, nil)", n, err)
	}
	if got := sessionCount(ctx, t, pool, first); got != 0 {
		t.Fatalf("first user rows = %d, want 0", got)
	}
	if _, err := store.Resolve(ctx, otherToken); err != nil {
		t.Fatalf("second user's session Resolve = %v, want success", err)
	}
}

func TestCredentialByLoginIgnoresCaseAndReportsDeletedUsers(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	store := session.NewPostgresStore(pool, fixedClock(startOfTime()))
	insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	gone := insertUser(ctx, t, pool, "bob_0002", "Bob", "Smith", testHash, false)
	deleteUser(ctx, t, pool, gone)

	c, err := store.CredentialByLogin(ctx, "ALICE_01")
	if err != nil {
		t.Fatalf("CredentialByLogin(ALICE_01): %v", err)
	}
	if c.User.Login != aliceLogin || !c.Active || c.PasswordHash != testHash {
		t.Fatalf("credential = %+v", c)
	}

	c, err = store.CredentialByLogin(ctx, "bob_0002")
	if err != nil {
		t.Fatalf("CredentialByLogin(deleted): %v", err)
	}
	if c.Active {
		t.Fatal("deleted user reported active")
	}

	if _, err := store.CredentialByLogin(ctx, "nobody_99"); !errors.Is(err, session.ErrUnknownLogin) {
		t.Fatalf("unknown login error = %v, want ErrUnknownLogin", err)
	}
}

// The sweeper's rule matches the lookup: it removes exactly the sessions that
// are no longer usable, and keeps the rest.
func TestDeleteExpiredRemovesOnlyExpiredSessions(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	clk := &fakeClock{t: startOfTime()}
	store := session.NewPostgresStore(pool, clk.Now)
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	day := func(d int) time.Time { return startOfTime().Add(time.Duration(d) * 24 * time.Hour) }

	// Created on day 0 and never used again: both limits passed by day 31.
	clk.t = day(0)
	if _, err := store.Create(ctx, uid); err != nil {
		t.Fatalf("Create old: %v", err)
	}
	// Created on day 0 and used every 6 days: past 30 days at day 31, but
	// only 6 days idle, so only the absolute limit has ended it.
	clk.t = day(0)
	absToken, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create absolute: %v", err)
	}
	for _, d := range []int{6, 12, 18, 24, 25} {
		clk.t = day(d)
		if _, err := store.Resolve(ctx, absToken); err != nil {
			t.Fatalf("Resolve absolute on day %d: %v", d, err)
		}
	}
	// Created and used on day 27: fresh at day 31.
	clk.t = day(27)
	freshToken, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create fresh: %v", err)
	}

	clk.t = day(31)
	removed, err := store.DeleteExpired(ctx)
	if err != nil || removed != 2 {
		t.Fatalf("DeleteExpired = (%d, %v), want (2, nil)", removed, err)
	}
	if _, err := store.Resolve(ctx, freshToken); err != nil {
		t.Fatalf("fresh session Resolve after sweep = %v, want success", err)
	}
}

// codeRefuser answers each refusal with the status the envelope would use.
type codeRefuser struct{}

func (codeRefuser) Unauthenticated(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusUnauthorized)
}

func (codeRefuser) Forbidden(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusForbidden)
}

func (codeRefuser) Failed(w http.ResponseWriter, _ *http.Request, _ error) {
	w.WriteHeader(http.StatusInternalServerError)
}

// AC-011 at the guard: no session is 401, a non-admin is 403, the admin passes.
func TestRequireAdminAgainstTheDatabase(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	store := session.NewPostgresStore(pool, fixedClock(startOfTime()))
	guard := session.NewGuard(store, codeRefuser{})
	adminID := insertUser(ctx, t, pool, "root_admin", "Ada", "Admin", testHash, true)
	memberID := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	adminToken, err := store.Create(ctx, adminID)
	if err != nil {
		t.Fatalf("Create admin: %v", err)
	}
	memberToken, err := store.Create(ctx, memberID)
	if err != nil {
		t.Fatalf("Create member: %v", err)
	}
	route := guard.RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	tests := []struct {
		name   string
		cookie string
		want   int
	}{
		{name: "no session", cookie: "", want: http.StatusUnauthorized},
		{name: "non-admin", cookie: memberToken, want: http.StatusForbidden},
		{name: "admin", cookie: adminToken, want: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
			if tt.cookie != "" {
				req.Header.Set("Cookie", session.CookieName+"="+tt.cookie)
			}
			rec := httptest.NewRecorder()
			route.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

// newRouter returns the real router, wired to the database like production.
func newRouter(pool *pgxpool.Pool, trusted netip.Addr) http.Handler {
	store := session.NewPostgresStore(pool, time.Now)
	return httpapi.NewRouter(httpapi.Deps{
		Pinger:       pool,
		Logger:       slog.New(slog.DiscardHandler),
		Registrar:    account.NewService(account.NewPostgresStore(pool)),
		Limiter:      ratelimit.New(ratelimit.NewPostgresStore(pool), ratelimit.SystemClock{}),
		Sessions:     store,
		Credentials:  store,
		Resolver:     store,
		TrustedProxy: trusted,
	})
}

// reply is one response, read in full so the connection is released.
type reply struct {
	status int
	header http.Header
	body   string
}

func send(t *testing.T, req *http.Request) reply {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body: %v", err)
	}
	return reply{status: resp.StatusCode, header: resp.Header, body: string(b)}
}

// postJSON sends a JSON POST with the given origin and optional session cookie.
func postJSON(t *testing.T, base, path, origin, body, cookie string) reply {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, base+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("building request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", origin)
	if cookie != "" {
		req.Header.Set("Cookie", session.CookieName+"="+cookie)
	}
	return send(t, req)
}

func getWithCookie(t *testing.T, base, path, cookie string) reply {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+path, nil)
	if err != nil {
		t.Fatalf("building request: %v", err)
	}
	if cookie != "" {
		req.Header.Set("Cookie", session.CookieName+"="+cookie)
	}
	return send(t, req)
}

// sessionCookie returns the value of the halufka_session Set-Cookie in r.
func sessionCookie(t *testing.T, r reply) *http.Cookie {
	t.Helper()
	resp := http.Response{Header: r.header}
	for _, c := range resp.Cookies() {
		if c.Name == session.CookieName {
			return c
		}
	}
	t.Fatalf("no %s cookie in %v", session.CookieName, r.header.Values("Set-Cookie"))
	return nil
}

const loginPath = "/api/v1/auth/login"

// loginBody returns the JSON login body for the given login and password.
func loginBody(login, pass string) string {
	return `{"login":"` + login + `","password":"` + pass + `"}`
}

// AC-007 end to end: a login sets the cookie with its attributes, and the
// cookie opens a session.
func TestLoginSetsSecureCookieAndTheSessionWorks(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatalf("password.Hash: %v", err)
	}
	insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", hash, false)
	ts := httptest.NewServer(newRouter(pool, netip.Addr{}))
	t.Cleanup(ts.Close)

	login := postJSON(t, ts.URL, loginPath, ts.URL, loginBody(aliceLogin, testPassword), "")

	if login.status != http.StatusOK {
		t.Fatalf("login status = %d, body %q", login.status, login.body)
	}
	c := sessionCookie(t, login)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Fatalf("cookie attributes = %+v", c)
	}
	if c.MaxAge <= 0 || time.Duration(c.MaxAge)*time.Second > session.AbsoluteLifetime {
		t.Fatalf("cookie Max-Age = %d, want within the 30-day lifetime", c.MaxAge)
	}
	me := getWithCookie(t, ts.URL, "/api/v1/auth/me", c.Value)
	if me.status != http.StatusOK || !strings.Contains(me.body, `"login":"alice_01"`) {
		t.Fatalf("me with the session cookie = %d %q", me.status, me.body)
	}
}

// AC-008 over HTTP: an unknown login and a wrong password give the same body.
func TestUnknownLoginAndWrongPasswordGiveTheSameBodyOverHTTP(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatalf("password.Hash: %v", err)
	}
	insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", hash, false)
	ts := httptest.NewServer(newRouter(pool, netip.Addr{}))
	t.Cleanup(ts.Close)

	bodies := make([]string, 0, 2)
	for _, login := range []string{"nobody_99", aliceLogin} {
		req, err := http.NewRequest(http.MethodPost, ts.URL+loginPath, strings.NewReader(loginBody(login, "wrong-password-1")))
		if err != nil {
			t.Fatalf("building request: %v", err)
		}
		req.Header.Set("Origin", ts.URL)
		req.Header.Set(headerRequestIDName, "fixed-request-id")
		r := send(t, req)
		if r.status != http.StatusUnauthorized {
			t.Fatalf("status for %q = %d, want 401", login, r.status)
		}
		bodies = append(bodies, r.body)
	}
	if bodies[0] != bodies[1] {
		t.Fatalf("bodies differ: %q vs %q", bodies[0], bodies[1])
	}
}

// AC-009 over HTTP: logout on one device ends that session only.
func TestLogoutOnOneDeviceKeepsTheOtherDeviceLoggedIn(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatalf("password.Hash: %v", err)
	}
	insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", hash, false)
	ts := httptest.NewServer(newRouter(pool, netip.Addr{}))
	t.Cleanup(ts.Close)
	laptop := sessionCookie(t, postJSON(t, ts.URL, loginPath, ts.URL, loginBody(aliceLogin, testPassword), "")).Value
	phone := sessionCookie(t, postJSON(t, ts.URL, loginPath, ts.URL, loginBody(aliceLogin, testPassword), "")).Value

	out := postJSON(t, ts.URL, "/api/v1/auth/logout", ts.URL, "", laptop)

	if out.status != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", out.status)
	}
	if r := getWithCookie(t, ts.URL, "/api/v1/auth/me", laptop); r.status != http.StatusUnauthorized {
		t.Fatalf("laptop after logout = %d, want 401", r.status)
	}
	if r := getWithCookie(t, ts.URL, "/api/v1/auth/me", phone); r.status != http.StatusOK {
		t.Fatalf("phone after laptop logout = %d, want 200", r.status)
	}
}

// AC-022: failures are counted per client address, and a refused attempt is
// not counted. Synthetic RemoteAddr values stand in for two clients.
func TestFailedLoginsAreCountedPerClientAddress(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatalf("password.Hash: %v", err)
	}
	insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", hash, false)
	router := newRouter(pool, netip.Addr{})

	attempt := func(remote, pass string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, loginPath, strings.NewReader(loginBody(aliceLogin, pass)))
		req.Host = testHost
		req.RemoteAddr = remote
		req.Header.Set("Origin", "http://"+testHost)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	for i := range 5 {
		if rec := attempt("192.0.2.1:40000", "wrong-password-1"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("failure %d from X: status %d, want 401", i+1, rec.Code)
		}
	}
	refused := attempt("192.0.2.1:40000", testPassword)
	if refused.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth attempt from X: status %d, want 429", refused.Code)
	}
	if secs, err := strconv.Atoi(refused.Header().Get("Retry-After")); err != nil || secs <= 0 {
		t.Fatalf("Retry-After = %q, want a positive number of seconds", refused.Header().Get("Retry-After"))
	}
	if rec := attempt("192.0.2.2:40000", "wrong-password-1"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("first failure from Y: status %d, want 401 (X's limit must not apply)", rec.Code)
	}
	if rec := attempt("192.0.2.1:40000", testPassword); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("X after refusal: status %d, want 429 still", rec.Code)
	}

	rows, err := pool.Query(ctx, `SELECT host(client_ip), failures FROM rate_limit_counters WHERE endpoint = 'login' ORDER BY client_ip`)
	if err != nil {
		t.Fatalf("reading counters: %v", err)
	}
	defer rows.Close()
	got := map[string]int{}
	for rows.Next() {
		var ip string
		var n int
		if err := rows.Scan(&ip, &n); err != nil {
			t.Fatalf("scanning counter: %v", err)
		}
		got[ip] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterating counters: %v", err)
	}
	if got["192.0.2.1"] != 5 || got["192.0.2.2"] != 1 || len(got) != 2 {
		t.Fatalf("counters = %v, want 192.0.2.1:5 and 192.0.2.2:1", got)
	}
}

const headerRequestIDName = "X-Request-Id"

// proxyCase is one row of the trusted-proxy matrix (REQ-052, AC-033, AC-045).
type proxyCase struct {
	name    string
	trusted netip.Addr
	realIP  string
	wantKey string
}

// AC-033 and AC-045: the client address that the limit counts depends on
// TRUSTED_PROXY_ADDR and the real connecting address. The test server listens
// on 127.0.0.1, so the connecting address is 127.0.0.1.
func TestRateLimitClientAddressFollowsTheTrustedProxyMatrix(t *testing.T) {
	tests := []proxyCase{
		{name: "no trusted proxy: header ignored", trusted: netip.Addr{}, realIP: "203.0.113.9", wantKey: "127.0.0.1"},
		{name: "trusted peer: header is the client", trusted: netip.MustParseAddr("127.0.0.1"), realIP: "203.0.113.9", wantKey: "203.0.113.9"},
		{name: "trusted peer without header: peer used", trusted: netip.MustParseAddr("127.0.0.1"), realIP: "", wantKey: "127.0.0.1"},
		{name: "trusted peer with invalid header: peer used", trusted: netip.MustParseAddr("127.0.0.1"), realIP: "not-an-ip", wantKey: "127.0.0.1"},
		{name: "other trusted address: header ignored", trusted: netip.MustParseAddr("10.0.0.1"), realIP: "203.0.113.9", wantKey: "127.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			pool := migratedPool(ctx, t)
			ts := httptest.NewServer(newRouter(pool, tt.trusted))
			t.Cleanup(ts.Close)
			host := strings.TrimPrefix(ts.URL, "http://")

			req, err := http.NewRequest(http.MethodPost, ts.URL+loginPath, strings.NewReader(loginBody(aliceLogin, "wrong-password-1")))
			if err != nil {
				t.Fatalf("building request: %v", err)
			}
			req.Header.Set("Origin", ts.URL)
			req.Header.Set("X-Forwarded-Proto", "http")
			req.Header.Set("X-Forwarded-Host", host)
			if tt.realIP != "" {
				req.Header.Set("X-Real-IP", tt.realIP)
			}
			if r := send(t, req); r.status != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body %q", r.status, r.body)
			}

			if got := counterKey(ctx, t, pool); got != tt.wantKey {
				t.Fatalf("counted client = %q, want %q", got, tt.wantKey)
			}
		})
	}
}

// counterKey returns the single client address that the login counter holds.
func counterKey(ctx context.Context, t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var ip string
	if err := pool.QueryRow(ctx,
		`SELECT host(client_ip) FROM rate_limit_counters WHERE endpoint = 'login'`).Scan(&ip); err != nil {
		t.Fatalf("reading login counter: %v", err)
	}
	return ip
}

// REQ-052 and REQ-056 with the real connecting address: the Origin check uses
// the forwarded scheme and host only from the trusted proxy.
func TestOriginCheckFollowsTheTrustedProxyMatrix(t *testing.T) {
	tests := []struct {
		name        string
		trusted     netip.Addr
		fwdProto    string
		fwdHost     string
		origin      string
		wantRefused bool
	}{
		{name: "trusted: forwarded https origin accepted", trusted: netip.MustParseAddr("127.0.0.1"), fwdProto: "https", fwdHost: "halufka.lan:3443", origin: "https://halufka.lan:3443", wantRefused: false},
		{name: "trusted: no forwarded scheme refused", trusted: netip.MustParseAddr("127.0.0.1"), fwdProto: "", fwdHost: "halufka.lan:3443", origin: "https://halufka.lan:3443", wantRefused: true},
		{name: "untrusted: forwarded scheme ignored, refused", trusted: netip.Addr{}, fwdProto: "https", fwdHost: "halufka.lan:3443", origin: "https://halufka.lan:3443", wantRefused: true},
		{name: "untrusted: own http origin accepted", trusted: netip.Addr{}, fwdProto: "", fwdHost: "", origin: "", wantRefused: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			pool := migratedPool(ctx, t)
			ts := httptest.NewServer(newRouter(pool, tt.trusted))
			t.Cleanup(ts.Close)

			origin := tt.origin
			if origin == "" {
				origin = ts.URL
			}
			req, err := http.NewRequest(http.MethodPost, ts.URL+loginPath, strings.NewReader(loginBody(aliceLogin, "wrong-password-1")))
			if err != nil {
				t.Fatalf("building request: %v", err)
			}
			req.Header.Set("Origin", origin)
			if tt.fwdProto != "" {
				req.Header.Set("X-Forwarded-Proto", tt.fwdProto)
			}
			if tt.fwdHost != "" {
				req.Header.Set("X-Forwarded-Host", tt.fwdHost)
			}
			r := send(t, req)

			if tt.wantRefused && r.status != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", r.status)
			}
			if !tt.wantRefused && r.status != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401 (origin accepted)", r.status)
			}
		})
	}
}

// AC-002 (session part): registration logs the new user in.
func TestRegisterLogsTheNewUserInOverHTTP(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	ts := httptest.NewServer(newRouter(pool, netip.Addr{}))
	t.Cleanup(ts.Close)
	body := `{"login":"alice_01","password":"` + testPassword + `","name":"Jose","surname":"Nunez"}`

	reg := postJSON(t, ts.URL, "/api/v1/auth/register", ts.URL, body, "")

	if reg.status != http.StatusCreated {
		t.Fatalf("register status = %d, body %q", reg.status, reg.body)
	}
	c := sessionCookie(t, reg)
	me := getWithCookie(t, ts.URL, "/api/v1/auth/me", c.Value)
	if me.status != http.StatusOK || !strings.Contains(me.body, `"login":"alice_01"`) {
		t.Fatalf("me after registration = %d %q", me.status, me.body)
	}
}

// A database failure is an error, not a missing session. The guard answers
// it with 500, so it must never reach the store's ErrNoSession or
// ErrUnknownLogin answers.
func TestStoreReportsDatabaseFailuresAsErrors(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	store := session.NewPostgresStore(pool, fixedClock(startOfTime()))
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
	token, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	pool.Close()

	if _, err := store.Create(ctx, uid); err == nil || errors.Is(err, session.ErrNoSession) {
		t.Errorf("Create on a closed pool = %v, want a database error", err)
	}
	if _, err := store.Resolve(ctx, token); err == nil || errors.Is(err, session.ErrNoSession) {
		t.Errorf("Resolve on a closed pool = %v, want a database error", err)
	}
	if err := store.Delete(ctx, token); err == nil {
		t.Errorf("Delete on a closed pool = nil, want a database error")
	}
	if _, err := store.DeleteUserSessions(ctx, uid); err == nil {
		t.Errorf("DeleteUserSessions on a closed pool = nil, want a database error")
	}
	if _, err := store.DeleteExpired(ctx); err == nil {
		t.Errorf("DeleteExpired on a closed pool = nil, want a database error")
	}
	if _, err := store.CredentialByLogin(ctx, aliceLogin); err == nil || errors.Is(err, session.ErrUnknownLogin) {
		t.Errorf("CredentialByLogin on a closed pool = %v, want a database error", err)
	}
}

// REQ-044 over HTTP: a deleted user gets the same 401 body as a wrong password.
func TestDeletedUserLoginIsRefusedLikeAWrongPassword(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	hash, err := password.Hash(testPassword)
	if err != nil {
		t.Fatalf("password.Hash: %v", err)
	}
	uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", hash, false)
	deleteUser(ctx, t, pool, uid)
	ts := httptest.NewServer(newRouter(pool, netip.Addr{}))
	t.Cleanup(ts.Close)

	deleted := postJSON(t, ts.URL, loginPath, ts.URL, loginBody(aliceLogin, testPassword), "")
	wrong := postJSON(t, ts.URL, loginPath, ts.URL, loginBody(aliceLogin, "wrong-password-1"), "")

	if deleted.status != http.StatusUnauthorized || wrong.status != http.StatusUnauthorized {
		t.Fatalf("statuses = %d and %d, want 401 and 401", deleted.status, wrong.status)
	}
	const message = `"message":"The details you entered do not match."`
	for name, r := range map[string]reply{"deleted": deleted, "wrong": wrong} {
		if !strings.Contains(r.body, `"code":"invalid_credentials"`) || !strings.Contains(r.body, message) {
			t.Errorf("%s login body = %q, want invalid_credentials with the approved message", name, r.body)
		}
	}
	if _, ok := sessionCookieIfAny(deleted); ok {
		t.Error("a deleted user's login set a session cookie")
	}
}

// sessionCookieIfAny returns the session cookie of r, and whether there is one.
func sessionCookieIfAny(r reply) (*http.Cookie, bool) {
	resp := http.Response{Header: r.header}
	for _, c := range resp.Cookies() {
		if c.Name == session.CookieName {
			return c, true
		}
	}
	return nil, false
}
