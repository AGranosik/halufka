//go:build integration

package db

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3/lock"

	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// holdWindow is how long the first run keeps the migration lock. goose's
// session locker retries pg_try_advisory_lock every 5 s, so a window longer
// than that means the second run has made at least one failed attempt while
// the lock was held.
const holdWindow = 7 * time.Second

// proceedWindow bounds how long the second run may take after the lock is
// released: one 5 s retry interval plus the migrations.
const proceedWindow = 30 * time.Second

type upOutcome struct {
	res []Result
	err error
}

// holdMigrationLock takes goose's migration lock (lock.DefaultLockID, the key
// the migrator's session locker uses) on a connection of its own, standing in
// for a first migration run. The returned function releases the lock and
// closes that connection.
func holdMigrationLock(ctx context.Context, t *testing.T, url string) func() {
	t.Helper()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect lock holder: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })

	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", lock.DefaultLockID).Scan(&locked); err != nil {
		t.Fatalf("take migration lock: %v", err)
	}
	if !locked {
		t.Fatalf("lock holder could not take migration lock %d", lock.DefaultLockID)
	}
	return func() {
		var unlocked bool
		if err := conn.QueryRow(ctx, "SELECT pg_advisory_unlock($1)", lock.DefaultLockID).Scan(&unlocked); err != nil {
			t.Fatalf("release migration lock: %v", err)
		}
		if !unlocked {
			t.Fatalf("pg_advisory_unlock(%d) returned false: lock was not held by the holder", lock.DefaultLockID)
		}
		_ = conn.Close(ctx)
	}
}

// appliedMigrationRows counts goose_db_version rows that record an applied
// migration (version 0 is goose's initial row, not a migration). It is 0 when
// the bookkeeping table does not exist yet.
func appliedMigrationRows(ctx context.Context, t *testing.T, url string) int {
	t.Helper()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	var exists bool
	if err := conn.QueryRow(ctx, "SELECT to_regclass('public.goose_db_version') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatalf("check goose_db_version: %v", err)
	}
	if !exists {
		return 0
	}
	var n int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM goose_db_version WHERE version_id > 0 AND is_applied").Scan(&n); err != nil {
		t.Fatalf("count applied migrations: %v", err)
	}
	return n
}

// TestMigrationWaitsForLock proves that a second migration run blocks while
// the first run holds the migration lock, and proceeds once it is released.
func TestMigrationWaitsForLock(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	url := dbtest.NewURL(t)

	pool, err := NewPool(ctx, PoolConfig{URL: url, MaxConns: 2})
	if err != nil {
		cancel()
		t.Fatalf("NewPool: %v", err)
	}
	// Cleanup runs after the defers below, so cancel stops a blocked Up before
	// the pool is closed; pgxpool.Close waits for acquired connections.
	t.Cleanup(pool.Close)
	m, err := NewMigrator(pool)
	if err != nil {
		cancel()
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	defer cancel()

	// (1) the first run holds the lock.
	release := holdMigrationLock(ctx, t, url)

	// (2) the second run starts while the lock is held.
	done := make(chan upOutcome, 1)
	go func() {
		res, err := m.Up(ctx)
		done <- upOutcome{res: res, err: err}
	}()

	// (3) while the lock is held, Up must not finish and must not apply anything.
	// goose's Up first checks for pending migrations without the lock, which
	// may create goose_db_version (CREATE TABLE IF NOT EXISTS); that table is
	// allowed here. No application table may exist and no migration may be recorded.
	select {
	case o := <-done:
		t.Fatalf("Up returned while the migration lock was held: results=%v err=%v", o.res, o.err)
	case <-time.After(holdWindow):
	}
	for _, name := range publicTables(ctx, t, url) {
		if name != "goose_db_version" {
			t.Fatalf("table %q exists while the migration lock was held; want only goose_db_version", name)
		}
	}
	if n := appliedMigrationRows(ctx, t, url); n != 0 {
		t.Fatalf("applied migration rows while the migration lock was held = %d, want 0", n)
	}

	// (4) the first run finishes.
	release()

	// (5) the second run proceeds and applies every migration.
	select {
	case o := <-done:
		if o.err != nil {
			t.Fatalf("Up after the lock was released: %v", o.err)
		}
		names := make([]string, 0, len(o.res))
		for _, r := range o.res {
			names = append(names, r.Name)
		}
		if !slices.Equal(names, expectedMigrations) {
			t.Fatalf("Up results after the lock was released = %v, want %v", names, expectedMigrations)
		}
	case <-time.After(proceedWindow):
		t.Fatalf("Up did not finish within %s after the migration lock was released", proceedWindow)
	}

	// (6) the second run leaves no advisory lock behind.
	if n := advisoryLocks(ctx, t, url); n != 0 {
		t.Errorf("advisory locks after Up = %d, want 0", n)
	}
}
