//go:build integration

package db

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// featureTables are the application tables created by 0003 to 0017, sorted.
var featureTables = []string{"event_match_results", "event_participations", "event_team_draw_members", "event_team_draws", "events", "password_resets", "rate_limit_counters", "room_invitations", "room_memberships", "rooms", "sessions", "users"}

func statusNames(st []Status) []string {
	out := make([]string, 0, len(st))
	for _, s := range st {
		out = append(out, s.Name)
	}
	return out
}

const advisoryLockCount = `SELECT count(*) FROM pg_locks
WHERE locktype = 'advisory'
AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`

func advisoryLocks(ctx context.Context, t *testing.T, url string) int {
	t.Helper()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var n int
	if err := conn.QueryRow(ctx, advisoryLockCount).Scan(&n); err != nil {
		t.Fatalf("count advisory locks: %v", err)
	}
	return n
}

func publicTables(ctx context.Context, t *testing.T, url string) []string {
	t.Helper()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename")
	if err != nil {
		t.Fatalf("query tables: %v", err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collect tables: %v", err)
	}
	return tables
}

func TestMigrationBaseline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	url := dbtest.NewURL(t)

	pool, err := NewPool(ctx, PoolConfig{URL: url, MaxConns: 2})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("Ping: %v", err)
	}
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	// (1) pending before Up.
	st, err := m.Status(ctx)
	if err != nil {
		t.Fatalf("Status before Up: %v", err)
	}
	if got := statusNames(st); !slices.Equal(got, expectedMigrations) {
		t.Fatalf("Status before Up names = %v, want %v", got, expectedMigrations)
	}
	for _, s := range st {
		if s.Applied {
			t.Fatalf("Status before Up: %s already applied", s.Name)
		}
	}
	if n := advisoryLocks(ctx, t, url); n != 0 {
		t.Errorf("advisory locks after Status = %d, want 0", n)
	}

	// (2) Up applies every migration in order.
	res, err := m.Up(ctx)
	if err != nil {
		t.Fatalf("Up: %v", err)
	}
	resNames := make([]string, 0, len(res))
	for _, r := range res {
		resNames = append(resNames, r.Name)
	}
	if !slices.Equal(resNames, expectedMigrations) {
		t.Fatalf("Up results = %v, want %v", resNames, expectedMigrations)
	}

	// (3) applied after.
	st, err = m.Status(ctx)
	if err != nil {
		t.Fatalf("Status after Up: %v", err)
	}
	if got := statusNames(st); !slices.Equal(got, expectedMigrations) {
		t.Fatalf("Status after Up names = %v, want %v", got, expectedMigrations)
	}
	for _, s := range st {
		if !s.Applied || s.AppliedAt.IsZero() {
			t.Fatalf("Status after Up: %s not applied: %+v", s.Name, s)
		}
	}

	// (4) second Up is a no-op.
	res, err = m.Up(ctx)
	if err != nil {
		t.Fatalf("second Up: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("second Up results = %+v, want none", res)
	}

	// (5) the public tables are goose bookkeeping plus exactly the feature tables.
	wantTables := append([]string{"goose_db_version"}, featureTables...)
	slices.Sort(wantTables)
	if got := publicTables(ctx, t, url); !slices.Equal(got, wantTables) {
		t.Fatalf("public tables = %v, want %v", got, wantTables)
	}

	// (6) no advisory lock left, checked from a separate connection to this test's database.
	if n := advisoryLocks(ctx, t, url); n != 0 {
		t.Errorf("advisory locks after Up/Status = %d, want 0", n)
	}
}
