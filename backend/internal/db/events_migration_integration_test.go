//go:build integration

package db

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// snapshotQueries return one text line per catalog entry of the public schema
// and one per row of the tables that exist before the events migrations.
var snapshotQueries = []string{
	`SELECT 'column ' || table_name::text || '.' || column_name::text || ' ' || data_type::text || ' ' ||
	        is_nullable::text || ' ' || coalesce(column_default, '') || ' ' || is_identity::text
	 FROM information_schema.columns WHERE table_schema = 'public'`,
	`SELECT 'constraint ' || conrelid::regclass::text || ' ' || conname::text || ' ' || pg_get_constraintdef(oid)
	 FROM pg_constraint WHERE connamespace = 'public'::regnamespace`,
	`SELECT 'index ' || indexname::text || ' ' || indexdef FROM pg_indexes WHERE schemaname = 'public'`,
	`SELECT 'row rooms ' || id::text || ' ' || name || ' ' || creator_user_id::text || ' ' ||
	        created_at::text || ' ' || coalesce(deleted_at::text, '') FROM rooms`,
	`SELECT 'row users ' || id::text || ' ' || login::text || ' ' || status FROM users`,
}

// snapshot returns the sorted lines of snapshotQueries.
func snapshot(ctx context.Context, t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	var out []string
	for _, q := range snapshotQueries {
		rows, err := pool.Query(ctx, q)
		if err != nil {
			t.Fatalf("snapshot query: %v", err)
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect snapshot: %v", err)
		}
		out = append(out, lines...)
	}
	slices.Sort(out)
	return out
}

// tableExists reports whether a table of the public schema exists.
func tableExists(ctx context.Context, t *testing.T, pool *pgxpool.Pool, name string) bool {
	t.Helper()
	var ok bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+name).Scan(&ok); err != nil {
		t.Fatalf("check table %s: %v", name, err)
	}
	return ok
}

// TestEventsMigrationsAreAddOnly applies 0001 to 0010, writes rooms and users
// data, then applies 0011 and 0012. Every existing catalog entry and row must be
// unchanged, and the only new entries are those of the two event tables (REQ-E053 to REQ-E055).
// It stops at 0012 (UpTo 12): the event types migrations 0013 to 0016 have their
// own test (event_types_migration_integration_test.go; plan decision C2).
func TestEventsMigrationsAreAddOnly(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := dbtest.NewPool(t, 4)
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	if _, err := m.provider.UpTo(ctx, 10); err != nil {
		t.Fatalf("UpTo 10: %v", err)
	}
	if tableExists(ctx, t, pool, "events") || tableExists(ctx, t, pool, "event_participations") {
		t.Fatal("an event table exists before 0011")
	}

	creator := insertUserRow(ctx, t, pool, "mig.creator", "Mia", "Vance")
	insertRoomRow(ctx, t, pool, creator)
	before := snapshot(ctx, t, pool)

	res, err := m.provider.UpTo(ctx, 12)
	if err != nil {
		t.Fatalf("UpTo 12: %v", err)
	}
	names := make([]string, 0, len(res))
	for _, r := range res {
		names = append(names, r.Source.Path)
	}
	want := []string{"0011_create_events_table.sql", "0012_create_event_participations_table.sql"}
	if !slices.Equal(names, want) {
		t.Fatalf("UpTo 12 applied %v, want %v", names, want)
	}

	after := snapshot(ctx, t, pool)
	for _, line := range before {
		if !slices.Contains(after, line) {
			t.Errorf("existing entry changed or removed: %s", line)
		}
	}
	for _, line := range after {
		if slices.Contains(before, line) {
			continue
		}
		if !strings.Contains(line, "events") && !strings.Contains(line, "event_participations") {
			t.Errorf("new entry outside the event tables: %s", line)
		}
	}
	if !tableExists(ctx, t, pool, "events") || !tableExists(ctx, t, pool, "event_participations") {
		t.Fatal("an event table is missing after UpTo 12")
	}
}

// TestEventsMigrationsApplyOneAtATime checks that 0011 alone is a complete state
// (one table per file, repo rule) and that 0012 applies after it on its own.
// It stops at 0012 (UpTo 12), as TestEventsMigrationsAreAddOnly does.
func TestEventsMigrationsApplyOneAtATime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := dbtest.NewPool(t, 4)
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	if _, err := m.provider.UpTo(ctx, 11); err != nil {
		t.Fatalf("UpTo 11: %v", err)
	}
	if !tableExists(ctx, t, pool, "events") {
		t.Fatal("events is missing after 0011")
	}
	if tableExists(ctx, t, pool, "event_participations") {
		t.Fatal("event_participations exists after 0011, before its own migration")
	}

	res, err := m.provider.UpTo(ctx, 12)
	if err != nil {
		t.Fatalf("UpTo 12: %v", err)
	}
	if len(res) != 1 || res[0].Source.Path != "0012_create_event_participations_table.sql" {
		t.Fatalf("UpTo 12 applied %+v, want only 0012", res)
	}
	if !tableExists(ctx, t, pool, "event_participations") {
		t.Fatal("event_participations is missing after 0012")
	}
}
