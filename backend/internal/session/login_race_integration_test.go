//go:build integration

package session_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/httpapi"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// afterLookup runs change once the credential has been read, so it commits in
// the gap between the lookup and the creation of the session.
type afterLookup struct {
	httpapi.Credentials
	change func(context.Context)
}

func (a afterLookup) CredentialByLogin(ctx context.Context, login string) (session.Credential, error) {
	c, err := a.Credentials.CredentialByLogin(ctx, login)
	a.change(ctx)
	return c, err
}

// failureCount returns the failed logins that the rate limit has counted.
func failureCount(ctx context.Context, t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(sum(failures), 0) FROM rate_limit_counters WHERE endpoint = 'login'`).Scan(&n); err != nil {
		t.Fatalf("reading login failures: %v", err)
	}
	return n
}

// REQ-026, REQ-044, REQ-059, AC-015, AC-048: a login that read its credential
// before a reset or a delete committed must not get a session afterwards.
func TestLoginInProgressGetsNoSessionAfterTheAccountChanges(t *testing.T) {
	const newPass = "fresh-staple-43"

	startReset := func(ctx context.Context, t *testing.T, resets *reset.Service, uid int64) string {
		t.Helper()
		token, err := resets.StartReset(ctx, uid)
		if err != nil {
			t.Errorf("StartReset: %v", err)
		}
		return token
	}

	tests := []struct {
		name   string
		admin  bool
		change func(ctx context.Context, t *testing.T, pool *pgxpool.Pool, uid int64)
	}{
		{
			name: "admin starts a reset",
			change: func(ctx context.Context, t *testing.T, pool *pgxpool.Pool, uid int64) {
				startReset(ctx, t, reset.NewService(reset.NewPostgresStore(pool)), uid)
			},
		},
		{
			name: "reset is started and completed",
			change: func(ctx context.Context, t *testing.T, pool *pgxpool.Pool, uid int64) {
				resets := reset.NewService(reset.NewPostgresStore(pool))
				token := startReset(ctx, t, resets, uid)
				if err := resets.Complete(ctx, token, aliceLogin, "Alice", "Liddell", newPass); err != nil {
					t.Errorf("Complete: %v", err)
				}
			},
		},
		{
			name:  "admin script sets a new password",
			admin: true,
			change: func(ctx context.Context, t *testing.T, pool *pgxpool.Pool, _ int64) {
				hash, err := password.Hash(newPass)
				if err != nil {
					t.Errorf("password.Hash: %v", err)
					return
				}
				if err := reset.NewPostgresStore(pool).SetAdminPassword(ctx, hash); err != nil {
					t.Errorf("SetAdminPassword: %v", err)
				}
			},
		},
		{
			name: "admin deletes the user",
			change: func(ctx context.Context, t *testing.T, pool *pgxpool.Pool, uid int64) {
				if _, err := reset.NewService(reset.NewPostgresStore(pool)).DeleteUser(ctx, uid+1, uid); err != nil {
					t.Errorf("DeleteUser: %v", err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			pool := migratedPool(ctx, t)
			hash, err := password.Hash(testPassword)
			if err != nil {
				t.Fatalf("password.Hash: %v", err)
			}
			uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", hash, tt.admin)
			store := session.NewPostgresStore(pool, time.Now)
			router := httpapi.NewRouter(httpapi.Deps{
				Pinger:   pool,
				Logger:   slog.New(slog.DiscardHandler),
				Limiter:  ratelimit.New(ratelimit.NewPostgresStore(pool), ratelimit.SystemClock{}),
				Sessions: store,
				Credentials: afterLookup{Credentials: store, change: func(ctx context.Context) {
					tt.change(ctx, t, pool, uid)
				}},
				Resolver:     store,
				TrustedProxy: netip.Addr{},
			})
			req := httptest.NewRequest(http.MethodPost, loginPath, strings.NewReader(loginBody(aliceLogin, testPassword)))
			req.Host = testHost
			req.Header.Set("Origin", "http://"+testHost)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401; body %q", rec.Code, rec.Body.String())
			}
			if body := rec.Body.String(); !strings.Contains(body, `"code":"invalid_credentials"`) ||
				!strings.Contains(body, `"message":"The details you entered do not match."`) {
				t.Errorf("body = %q, want invalid_credentials with the approved message", body)
			}
			if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
				t.Errorf("Set-Cookie = %v, want none", got)
			}
			if n := sessionCount(ctx, t, pool, uid); n != 0 {
				t.Errorf("session rows = %d, want 0", n)
			}
			if n := failureCount(ctx, t, pool); n != 1 {
				t.Errorf("counted failures = %d, want 1", n)
			}
		})
	}
}
