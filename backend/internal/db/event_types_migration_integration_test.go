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

// eventRowQueries return one text line per row of the event tables, with every
// column that exists before 0013.
var eventRowQueries = []string{
	`SELECT 'row events ' || id::text || ' ' || room_id::text || ' ' || name || ' ' || starts_at::text || ' ' ||
	        maximum_users::text || ' ' || created_at::text || ' ' || coalesce(deleted_at::text, '') FROM events`,
	`SELECT 'row event_participations ' || id::text || ' ' || event_id::text || ' ' || user_id::text || ' ' || role || ' ' ||
	        joined_at::text || ' ' || coalesce(ended_at::text, '') || ' ' || coalesce(end_reason, '') FROM event_participations`,
}

// eventTypesEntry reports whether a snapshot line is a catalog entry that 0013 to
// 0016 may add: the two events columns, their checks, and the two draw tables.
func eventTypesEntry(line string) bool {
	for _, prefix := range []string{
		"column events.type ", "column events.team_size ",
		"constraint events events_type_check ", "constraint events events_team_size_check ",
		"column event_team_draws.", "constraint event_team_draws ", "index event_team_draws_",
		"column event_team_draw_members.", "constraint event_team_draw_members ", "index event_team_draw_members_",
	} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// eventsSnapshot is snapshot plus the rows of the event tables.
func eventsSnapshot(ctx context.Context, t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	out := snapshot(ctx, t, pool)
	for _, q := range eventRowQueries {
		rows, err := pool.Query(ctx, q)
		if err != nil {
			t.Fatalf("event rows query: %v", err)
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect event rows: %v", err)
		}
		out = append(out, lines...)
	}
	slices.Sort(out)
	return out
}

// upToOne applies the migrations up to version and fails unless exactly the one named file was applied.
func upToOne(ctx context.Context, t *testing.T, m *Migrator, version int64, want string) {
	t.Helper()
	res, err := m.provider.UpTo(ctx, version)
	if err != nil {
		t.Fatalf("UpTo %d: %v", version, err)
	}
	if len(res) != 1 || res[0].Source.Path != want {
		t.Fatalf("UpTo %d applied %v, want only %s", version, res, want)
	}
}

// TestEventTypesMigrationsKeepExistingData applies 0001 to 0012, writes users, a room,
// events and participations, then applies 0013 to 0016 (event types spec AC-T005, REQ-T012,
// REQ-T017, section 11). Every existing catalog entry and row is unchanged, every existing
// event has type null and team_size null, and the only new catalog entries are those of
// the two events columns and the two draw tables.
func TestEventTypesMigrationsKeepExistingData(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := dbtest.NewPool(t, 4)
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	if _, err := m.provider.UpTo(ctx, 12); err != nil {
		t.Fatalf("UpTo 12: %v", err)
	}
	if cols := columnNames(ctx, t, pool, "events"); slices.Contains(cols, "type") || slices.Contains(cols, "team_size") {
		t.Fatalf("events columns before 0013 = %v, want no type and no team_size", cols)
	}
	if tableExists(ctx, t, pool, "event_team_draws") || tableExists(ctx, t, pool, "event_team_draw_members") {
		t.Fatal("a draw table exists before 0015")
	}

	creator := insertUserRow(ctx, t, pool, "old.creator", "Ola", "Berg")
	joiner := insertUserRow(ctx, t, pool, "old.joiner", "Ivo", "Lind")
	roomID := insertRoomRow(ctx, t, pool, creator)
	joinedAt := eventCreatedAt
	for _, e := range []struct {
		name    string
		maximum int
		deleted bool
	}{
		{"Board game night", 2, false},
		{"Hall ball", 50, false},
		{"Old quiz", 10, true},
	} {
		id := insertEventRow(ctx, t, pool, roomID, e.name, e.maximum)
		execOK(ctx, t, pool, insertParticipationSQL, id, creator, "creator", joinedAt, nil, nil)
		execOK(ctx, t, pool, insertParticipationSQL, id, joiner, "participant", joinedAt, joinedAt.Add(time.Hour), "left")
		if e.deleted {
			execOK(ctx, t, pool, `UPDATE events SET deleted_at = $2 WHERE id = $1`, id, joinedAt.Add(2*time.Hour))
		}
	}
	before := eventsSnapshot(ctx, t, pool)

	res, err := m.provider.UpTo(ctx, 16)
	if err != nil {
		t.Fatalf("UpTo 16: %v", err)
	}
	names := make([]string, 0, len(res))
	for _, r := range res {
		names = append(names, r.Source.Path)
	}
	want := []string{"0013_add_events_type.sql", "0014_add_events_team_size.sql",
		"0015_create_event_team_draws_table.sql", "0016_create_event_team_draw_members_table.sql"}
	if !slices.Equal(names, want) {
		t.Fatalf("UpTo 16 applied %v, want %v", names, want)
	}

	after := eventsSnapshot(ctx, t, pool)
	for _, line := range before {
		if !slices.Contains(after, line) {
			t.Errorf("existing entry or row changed or removed: %s", line)
		}
	}
	for _, line := range after {
		if !slices.Contains(before, line) && !eventTypesEntry(line) {
			t.Errorf("new entry outside the event types columns and tables: %s", line)
		}
	}

	if n := queryCount(ctx, t, pool, `SELECT count(*) FROM events WHERE type IS NULL AND team_size IS NULL`); n != 3 {
		t.Fatalf("events with type null and team_size null = %d, want all 3 (REQ-T012, REQ-T017)", n)
	}
	if n := queryCount(ctx, t, pool, `SELECT count(*) FROM events`); n != 3 {
		t.Fatalf("events = %d, want 3", n)
	}
	if n := queryCount(ctx, t, pool, `SELECT (SELECT count(*) FROM event_team_draws) + (SELECT count(*) FROM event_team_draw_members)`); n != 0 {
		t.Fatalf("draw rows after the migrations = %d, want none", n)
	}
}

// TestEventTypesMigrationsApplyOneAtATime checks that each of 0013 to 0016 applies on
// its own and leaves a complete state (one concern per file, repo rule REQ-058).
// It stops at 0016 (UpTo 16), so a later migration does not change it.
func TestEventTypesMigrationsApplyOneAtATime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := dbtest.NewPool(t, 4)
	m, err := NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()

	if _, err := m.provider.UpTo(ctx, 12); err != nil {
		t.Fatalf("UpTo 12: %v", err)
	}
	creator := insertUserRow(ctx, t, pool, "step.creator", "Sia", "Holm")
	roomID := insertRoomRow(ctx, t, pool, creator)
	insert := func(typ, teamSize any) []any {
		return []any{roomID, "Hall ball", eventStartsAt, 10, eventCreatedAt, typ, teamSize}
	}

	upToOne(ctx, t, m, 13, "0013_add_events_type.sql")
	cols := columnNames(ctx, t, pool, "events")
	if !slices.Contains(cols, "type") || slices.Contains(cols, "team_size") {
		t.Fatalf("events columns after 0013 = %v, want type and no team_size", cols)
	}
	if tableExists(ctx, t, pool, "event_team_draws") {
		t.Fatal("event_team_draws exists after 0013, before its own migration")
	}
	execFails(ctx, t, pool, sqlCheckViolation, "events_type_check",
		`INSERT INTO events (room_id, name, starts_at, maximum_users, created_at, type) VALUES ($1, $2, $3, $4, $5, $6)`,
		roomID, "Hall ball", eventStartsAt, 10, eventCreatedAt, "futsal")
	insertEventRow(ctx, t, pool, roomID, "No type", 10)

	upToOne(ctx, t, m, 14, "0014_add_events_team_size.sql")
	if cols := columnNames(ctx, t, pool, "events"); !slices.Contains(cols, "team_size") {
		t.Fatalf("events columns after 0014 = %v, want team_size", cols)
	}
	if tableExists(ctx, t, pool, "event_team_draws") {
		t.Fatal("event_team_draws exists after 0014, before its own migration")
	}
	execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check", insertTypedEventSQL, insert(footballMatch, nil)...)
	eventID := insertTypedEventRow(ctx, t, pool, roomID, 10, footballMatch, 4)

	upToOne(ctx, t, m, 15, "0015_create_event_team_draws_table.sql")
	if !tableExists(ctx, t, pool, "event_team_draws") {
		t.Fatal("event_team_draws is missing after 0015")
	}
	if tableExists(ctx, t, pool, "event_team_draw_members") {
		t.Fatal("event_team_draw_members exists after 0015, before its own migration")
	}
	drawID := insertDrawRow(ctx, t, pool, eventID, creator, drawnAt)

	upToOne(ctx, t, m, 16, "0016_create_event_team_draw_members_table.sql")
	if !tableExists(ctx, t, pool, "event_team_draw_members") {
		t.Fatal("event_team_draw_members is missing after 0016")
	}
	execOK(ctx, t, pool, insertDrawMemberSQL, drawID, creator, "A")
}
