//go:build integration

package session_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/session"
)

const otherHash = "$argon2id$v=19$m=19456,t=2,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

// openReset writes an open reset for the user.
const openReset = `INSERT INTO password_resets (user_id, token_hash) VALUES ($1, sha256('reset'))`

func TestCreateForLoginStartsASessionOnlyForTheVerifiedCredential(t *testing.T) {
	tests := []struct {
		name     string
		setup    string // run with the user id before the login
		verified string
		wantErr  error
	}{
		{name: "unchanged account", verified: testHash},
		{name: "password changed", verified: otherHash, wantErr: session.ErrCredentialChanged},
		{name: "open reset", setup: openReset, verified: testHash, wantErr: session.ErrCredentialChanged},
		{
			name:     "deleted user",
			setup:    `UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`,
			verified: testHash,
			wantErr:  session.ErrCredentialChanged,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			pool := migratedPool(ctx, t)
			store := session.NewPostgresStore(pool, time.Now)
			uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
			if tt.setup != "" {
				if _, err := pool.Exec(ctx, tt.setup, uid); err != nil {
					t.Fatalf("setup: %v", err)
				}
			}

			token, err := store.CreateForLogin(ctx, uid, tt.verified)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateForLogin error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if token != "" || sessionCount(ctx, t, pool, uid) != 0 {
					t.Fatalf("token = %q and a row may exist after a refusal", token)
				}
				return
			}
			if user, err := store.Resolve(ctx, token); err != nil || user.ID != uid {
				t.Fatalf("Resolve = (%+v, %v), want user %d", user, err, uid)
			}
		})
	}
}

// waitForLockWaiter returns once some statement in the database of pool is
// waiting for a lock.
func waitForLockWaiter(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	// A connection of its own: the pool is busy with the two parties.
	conn, err := pgx.ConnectConfig(ctx, pool.Config().ConnConfig)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		var waiting bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
WHERE datname = current_database() AND wait_event_type = 'Lock')`).Scan(&waiting); err != nil {
			t.Fatalf("waiting for the login to block: %v", err)
		}
		if waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("the login never waited for the lock: %v", ctx.Err())
		case <-tick.C:
		}
	}
}

// REQ-026: a login that arrives while a change is not yet committed waits for
// it, and then sees what it wrote.
func TestCreateForLoginWaitsForAnUncommittedChange(t *testing.T) {
	tests := []struct {
		name   string
		change []string // run in order, each with the user id
	}{
		{name: "reset being started", change: []string{
			`SELECT id FROM users WHERE id = $1 FOR UPDATE`,
			openReset,
			`DELETE FROM sessions WHERE user_id = $1`,
		}},
		{name: "password being changed", change: []string{
			`UPDATE users SET password_hash = '` + otherHash + `' WHERE id = $1`,
			`DELETE FROM sessions WHERE user_id = $1`,
		}},
		{name: "user being deleted", change: []string{
			`SELECT id FROM users WHERE id = $1 FOR UPDATE`,
			`UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`,
			`DELETE FROM sessions WHERE user_id = $1`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			pool := migratedPool(ctx, t)
			store := session.NewPostgresStore(pool, time.Now)
			uid := insertUser(ctx, t, pool, aliceLogin, "Alice", "Liddell", testHash, false)
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Begin: %v", err)
			}
			defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
			for _, stmt := range tt.change {
				if _, err := tx.Exec(ctx, stmt, uid); err != nil {
					t.Fatalf("%s: %v", stmt, err)
				}
			}

			result := make(chan error, 1)
			go func() {
				_, err := store.CreateForLogin(ctx, uid, testHash)
				result <- err
			}()
			waitForLockWaiter(ctx, t, pool)
			if err := tx.Commit(ctx); err != nil {
				t.Fatalf("Commit: %v", err)
			}

			if err := <-result; !errors.Is(err, session.ErrCredentialChanged) {
				t.Fatalf("CreateForLogin = %v, want ErrCredentialChanged", err)
			}
			if n := sessionCount(ctx, t, pool, uid); n != 0 {
				t.Fatalf("session rows = %d, want 0", n)
			}
		})
	}
}

// A database failure is not a refused login: the handler answers it with 500.
func TestCreateForLoginReportsDatabaseFailuresAsErrors(t *testing.T) {
	ctx := t.Context()
	pool := migratedPool(ctx, t)
	store := session.NewPostgresStore(pool, time.Now)
	pool.Close()

	if _, err := store.CreateForLogin(ctx, 1, testHash); err == nil || errors.Is(err, session.ErrCredentialChanged) {
		t.Fatalf("CreateForLogin on a closed pool = %v, want a database error", err)
	}
}
