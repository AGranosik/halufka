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
)

// sqlGeneratedAlways is the SQLSTATE of an explicit value for a GENERATED ALWAYS identity column.
const sqlGeneratedAlways = "428C9"

// footballMatch is the only event type of this version (event types spec REQ-T002, REQ-T014).
const footballMatch = "football_match"

const (
	insertTypedEventSQL = `INSERT INTO events (room_id, name, starts_at, maximum_users, created_at, type, team_size)
VALUES ($1, $2, $3, $4, $5, $6, $7)`
	insertDrawSQL       = `INSERT INTO event_team_draws (event_id, drawn_by_user_id, drawn_at) VALUES ($1, $2, $3)`
	insertDrawMemberSQL = `INSERT INTO event_team_draw_members (draw_id, user_id, team) VALUES ($1, $2, $3)`
	latestDrawSQL       = `SELECT id FROM event_team_draws WHERE event_id = $1 ORDER BY id DESC LIMIT 1`
)

// drawnAt is the draw time of the fixtures: after the event was created.
var drawnAt = eventCreatedAt.Add(time.Hour)

// insertTypedEventRow inserts an event with a type and a team size and returns its id.
func insertTypedEventRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, roomID int64, maximumUsers int, typ any, teamSize any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(ctx, insertTypedEventSQL+" RETURNING id",
		roomID, "Hall ball", eventStartsAt, maximumUsers, eventCreatedAt, typ, teamSize).Scan(&id); err != nil {
		t.Fatalf("insert event of type %v with team size %v: %v", typ, teamSize, err)
	}
	return id
}

// insertDrawRow inserts a draw of the event and returns its id.
func insertDrawRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, eventID, drawnBy int64, at time.Time) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(ctx, insertDrawSQL+" RETURNING id", eventID, drawnBy, at).Scan(&id); err != nil {
		t.Fatalf("insert draw of event %d: %v", eventID, err)
	}
	return id
}

// TestEventsTypeAndTeamSizeConstraints checks events.type (0013) and events.team_size (0014):
// event types spec REQ-T010 to REQ-T018, section 6, AC-T017.
func TestEventsTypeAndTeamSizeConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f := newEventFixture(ctx, t)
	pool, roomID := f.pool, f.roomID
	insert := func(maximumUsers int, typ, teamSize any) []any {
		return []any{roomID, "Hall ball", eventStartsAt, maximumUsers, eventCreatedAt, typ, teamSize}
	}

	t.Run("an event with no type has no team size (REQ-T010, REQ-T017)", func(t *testing.T) {
		execOK(ctx, t, pool, insertTypedEventSQL, insert(10, nil, nil)...)
		execOK(ctx, t, pool, insertEventSQL, roomID, "Quiz", eventStartsAt, 10, eventCreatedAt)
		if n := queryCount(ctx, t, pool, `SELECT count(*) FROM events WHERE type IS NULL AND team_size IS NULL`); n != 2 {
			t.Fatalf("events with no type and no team size = %d, want 2", n)
		}
	})

	t.Run("a football match with a valid team size is accepted (REQ-T016, REQ-T018)", func(t *testing.T) {
		for _, c := range []struct{ maximum, size int }{{2, 2}, {10, 4}, {10, 10}, {50, 50}} {
			execOK(ctx, t, pool, insertTypedEventSQL, insert(c.maximum, footballMatch, c.size)...)
		}
	})

	t.Run("the type is football_match or null (REQ-T002, REQ-T014)", func(t *testing.T) {
		for _, typ := range []string{"futsal", "", "Football_match", "football match", "football_match "} {
			execFails(ctx, t, pool, sqlCheckViolation, "events_type_check", insertTypedEventSQL, insert(10, typ, 4)...)
		}
	})

	t.Run("an event with no type and a team size is refused (REQ-T017)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check", insertTypedEventSQL, insert(10, nil, 4)...)
	})

	t.Run("a football match without a team size is refused (REQ-T015)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check", insertTypedEventSQL, insert(10, footballMatch, nil)...)
	})

	t.Run("the team size is an even whole number from 2 to 50 (REQ-T016)", func(t *testing.T) {
		for _, size := range []int{0, 3, -2, 1, 9} {
			execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check", insertTypedEventSQL, insert(10, footballMatch, size)...)
		}
		for _, size := range []int{51, 52} {
			execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check", insertTypedEventSQL, insert(50, footballMatch, size)...)
		}
	})

	t.Run("the team size is not above the maximum (REQ-T018)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check", insertTypedEventSQL, insert(4, footballMatch, 6)...)
	})

	t.Run("a change cannot leave the team size above the maximum (REQ-T018)", func(t *testing.T) {
		id := insertTypedEventRow(ctx, t, pool, roomID, 10, footballMatch, 8)
		execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check",
			`UPDATE events SET maximum_users = 6 WHERE id = $1`, id)
		execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check",
			`UPDATE events SET team_size = 12 WHERE id = $1`, id)
		execOK(ctx, t, pool, `UPDATE events SET maximum_users = 6, team_size = 6 WHERE id = $1`, id)
		execOK(ctx, t, pool, `UPDATE events SET team_size = 2 WHERE id = $1`, id)
	})

	t.Run("a football match cannot lose its team size (REQ-T015, REQ-T019)", func(t *testing.T) {
		id := insertTypedEventRow(ctx, t, pool, roomID, 10, footballMatch, 4)
		execFails(ctx, t, pool, sqlCheckViolation, "events_team_size_check",
			`UPDATE events SET team_size = NULL WHERE id = $1`, id)
	})
}

// TestEventTeamDrawsConstraints checks event_team_draws (0015): event types spec REQ-T029,
// REQ-T031, REQ-T056, section 6, AC-T017.
func TestEventTeamDrawsConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f := newEventFixture(ctx, t)
	pool := f.pool
	eventID := insertTypedEventRow(ctx, t, pool, f.roomID, 10, footballMatch, 4)

	t.Run("a draw is accepted (REQ-T029)", func(t *testing.T) {
		execOK(ctx, t, pool, insertDrawSQL, eventID, f.creator, drawnAt)
	})

	t.Run("the latest draw is the one with the highest id, whatever its drawn_at (REQ-T029)", func(t *testing.T) {
		first := insertDrawRow(ctx, t, pool, eventID, f.creator, drawnAt.Add(time.Hour))
		second := insertDrawRow(ctx, t, pool, eventID, f.creator, drawnAt)
		if second <= first {
			t.Fatalf("second draw id %d is not above the first %d; ids must follow insert order", second, first)
		}
		var latest int64
		if err := pool.QueryRow(ctx, latestDrawSQL, eventID).Scan(&latest); err != nil {
			t.Fatalf("read latest draw: %v", err)
		}
		if latest != second {
			t.Fatalf("latest draw = %d, want %d", latest, second)
		}
	})

	t.Run("the id is always generated (REQ-T029)", func(t *testing.T) {
		_, err := pool.Exec(ctx,
			`INSERT INTO event_team_draws (id, event_id, drawn_by_user_id, drawn_at) VALUES ($1, $2, $3, $4)`,
			int64(999999), eventID, f.creator, drawnAt)
		expectSQLState(t, err, sqlGeneratedAlways)
	})

	t.Run("drawn_at has no database default (rooms ACCEPT-B10)", func(t *testing.T) {
		_, err := pool.Exec(ctx, `INSERT INTO event_team_draws (event_id, drawn_by_user_id) VALUES ($1, $2)`, eventID, f.creator)
		expectSQLState(t, err, sqlNotNullViolation)
	})

	t.Run("the event and the user must exist", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draws_event_id_fkey", insertDrawSQL, int64(987654), f.creator, drawnAt)
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draws_drawn_by_user_id_fkey", insertDrawSQL, eventID, int64(987654), drawnAt)
	})

	t.Run("a user who ran a draw cannot be hard-deleted", func(t *testing.T) {
		execOK(ctx, t, pool, insertDrawSQL, eventID, f.other, drawnAt)
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draws_drawn_by_user_id_fkey", `DELETE FROM users WHERE id = $1`, f.other)
	})

	t.Run("an event with draws cannot be hard-deleted (REQ-T031)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draws_event_id_fkey", `DELETE FROM events WHERE id = $1`, eventID)
	})

	t.Run("an event delete keeps its draws (REQ-T031)", func(t *testing.T) {
		before := queryCount(ctx, t, pool, `SELECT count(*) FROM event_team_draws WHERE event_id = $1`, eventID)
		execOK(ctx, t, pool, `UPDATE events SET deleted_at = $2 WHERE id = $1`, eventID, drawnAt)
		if after := queryCount(ctx, t, pool, `SELECT count(*) FROM event_team_draws WHERE event_id = $1`, eventID); after != before {
			t.Fatalf("draws after the soft delete = %d, want %d", after, before)
		}
	})
}

// TestEventTeamDrawMembersConstraints checks event_team_draw_members (0016): event types spec
// REQ-T024, REQ-T027, REQ-T029, REQ-T030, section 6, AC-T017.
func TestEventTeamDrawMembersConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f := newEventFixture(ctx, t)
	pool := f.pool
	eventID := insertTypedEventRow(ctx, t, pool, f.roomID, 10, footballMatch, 2)
	drawID := insertDrawRow(ctx, t, pool, eventID, f.creator, drawnAt)

	t.Run("one member in team A and one in team B are accepted (REQ-T024, REQ-T027)", func(t *testing.T) {
		execOK(ctx, t, pool, insertDrawMemberSQL, drawID, f.creator, "A")
		execOK(ctx, t, pool, insertDrawMemberSQL, drawID, f.joiner, "B")
	})

	t.Run("the team is A or B (REQ-T027)", func(t *testing.T) {
		for _, team := range []string{"C", "a", "b", "", "Team A", "AB"} {
			execFails(ctx, t, pool, sqlCheckViolation, "event_team_draw_members_team_check", insertDrawMemberSQL, drawID, f.other, team)
		}
	})

	t.Run("the team is required", func(t *testing.T) {
		_, err := pool.Exec(ctx, insertDrawMemberSQL, drawID, f.other, nil)
		expectSQLState(t, err, sqlNotNullViolation)
	})

	t.Run("a person is in at most one team of a draw (REQ-T024)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlUniqueViolation, "event_team_draw_members_draw_id_user_id_key", insertDrawMemberSQL, drawID, f.joiner, "B")
		execFails(ctx, t, pool, sqlUniqueViolation, "event_team_draw_members_draw_id_user_id_key", insertDrawMemberSQL, drawID, f.joiner, "A")
	})

	t.Run("a person may be in the teams of a later draw (REQ-T029)", func(t *testing.T) {
		later := insertDrawRow(ctx, t, pool, eventID, f.creator, drawnAt.Add(time.Minute))
		execOK(ctx, t, pool, insertDrawMemberSQL, later, f.joiner, "A")
		execOK(ctx, t, pool, insertDrawMemberSQL, later, f.creator, "B")
	})

	t.Run("the id is always generated", func(t *testing.T) {
		_, err := pool.Exec(ctx, `INSERT INTO event_team_draw_members (id, draw_id, user_id, team) VALUES ($1, $2, $3, $4)`,
			int64(999999), drawID, f.other, "A")
		expectSQLState(t, err, sqlGeneratedAlways)
	})

	t.Run("the draw and the user must exist", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draw_members_draw_id_fkey", insertDrawMemberSQL, int64(987654), f.other, "A")
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draw_members_user_id_fkey", insertDrawMemberSQL, drawID, int64(987654), "A")
	})

	t.Run("a draw with members cannot be hard-deleted (REQ-T029)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draw_members_draw_id_fkey", `DELETE FROM event_team_draws WHERE id = $1`, drawID)
	})

	t.Run("a user in a team cannot be hard-deleted (REQ-T030)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_team_draw_members_user_id_fkey", `DELETE FROM users WHERE id = $1`, f.joiner)
	})
}

// TestEventTypesSchemaShape checks the columns, identities, indexes and rules that
// 0013 to 0016 declare (event types spec section 6, AC-T017), so a change to them shows up here.
// The ON DELETE RESTRICT rule and the index on every foreign key are checked for every table,
// these included, by TestSchemaConformsToMigrationRules; no migration has a down step
// (TestMigrationFilesFollowRules).
func TestEventTypesSchemaShape(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)

	t.Run("event_team_draws columns", func(t *testing.T) {
		got := columnNames(ctx, t, pool, "event_team_draws")
		want := []string{"drawn_at", "drawn_by_user_id", "event_id", "id"}
		if !slices.Equal(got, want) {
			t.Fatalf("event_team_draws columns = %v, want %v", got, want)
		}
	})

	t.Run("event_team_draw_members columns", func(t *testing.T) {
		got := columnNames(ctx, t, pool, "event_team_draw_members")
		want := []string{"draw_id", "id", "team", "user_id"}
		if !slices.Equal(got, want) {
			t.Fatalf("event_team_draw_members columns = %v, want %v", got, want)
		}
	})

	t.Run("events.type is nullable text and events.team_size nullable integer, with no default (REQ-T012, REQ-T017)", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT column_name::text || ' ' || data_type::text || ' ' || is_nullable::text || ' ' || coalesce(column_default, '')
FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = 'events' AND column_name IN ('type', 'team_size')
ORDER BY column_name`)
		if err != nil {
			t.Fatalf("query columns: %v", err)
		}
		got, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatalf("collect columns: %v", err)
		}
		want := []string{"team_size integer YES ", "type text YES "}
		if !slices.Equal(got, want) {
			t.Fatalf("columns = %q, want %q", got, want)
		}
	})

	t.Run("no column of the draw tables has a database default (rooms ACCEPT-B10)", func(t *testing.T) {
		if n := queryCount(ctx, t, pool,
			`SELECT count(*) FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = ANY($1) AND column_default IS NOT NULL`,
			[]string{"event_team_draws", "event_team_draw_members"}); n != 0 {
			t.Fatalf("%d columns have a database default, want none", n)
		}
	})

	t.Run("draw ids are GENERATED ALWAYS AS IDENTITY with no CACHE option (REQ-T029, REQ-T056)", func(t *testing.T) {
		for _, table := range []string{"event_team_draws", "event_team_draw_members"} {
			var identity, generation string
			var cache, increment int64
			err := pool.QueryRow(ctx, `SELECT c.is_identity::text, c.identity_generation::text, s.seqcache, s.seqincrement
FROM information_schema.columns c
JOIN pg_sequence s ON s.seqrelid = pg_get_serial_sequence($2, 'id')::regclass
WHERE c.table_schema = 'public' AND c.table_name = $1 AND c.column_name = 'id'`, table, "public."+table).
				Scan(&identity, &generation, &cache, &increment)
			if err != nil {
				t.Fatalf("read %s.id identity: %v", table, err)
			}
			if identity != "YES" || generation != "ALWAYS" || cache != 1 || increment != 1 {
				t.Fatalf("%s.id identity=%q generation=%q cache=%d increment=%d, want YES ALWAYS 1 1",
					table, identity, generation, cache, increment)
			}
		}
	})

	t.Run("the type and team size rules are declared (section 6)", func(t *testing.T) {
		if def := constraintDef(ctx, t, pool, "events", "events_type_check"); !strings.Contains(def, "'football_match'") {
			t.Fatalf("events_type_check = %s", def)
		}
		def := constraintDef(ctx, t, pool, "events", "events_team_size_check")
		for _, want := range []string{"(type IS NULL) = (team_size IS NULL)", "team_size % 2", "team_size <= maximum_users"} {
			if !strings.Contains(def, want) {
				t.Fatalf("events_team_size_check = %s, want it to contain %q", def, want)
			}
		}
	})

	t.Run("the team is A or B and a person is in one team per draw (REQ-T024, REQ-T027)", func(t *testing.T) {
		if def := constraintDef(ctx, t, pool, "event_team_draw_members", "event_team_draw_members_team_check"); !strings.Contains(def, "'A'") || !strings.Contains(def, "'B'") {
			t.Fatalf("event_team_draw_members_team_check = %s", def)
		}
		if def := constraintDef(ctx, t, pool, "event_team_draw_members", "event_team_draw_members_draw_id_user_id_key"); def != "UNIQUE (draw_id, user_id)" {
			t.Fatalf("event_team_draw_members_draw_id_user_id_key = %s", def)
		}
	})

	t.Run("indexes of the draw tables", func(t *testing.T) {
		for name, cols := range map[string]string{
			"event_team_draws_event_id_id_idx":            "(event_id, id)",
			"event_team_draws_drawn_by_user_id_idx":       "(drawn_by_user_id)",
			"event_team_draw_members_user_id_idx":         "(user_id)",
			"event_team_draw_members_draw_id_user_id_key": "(draw_id, user_id)",
		} {
			if def := indexDef(ctx, t, pool, name); !strings.Contains(def, cols) {
				t.Fatalf("index %s = %s, want columns %s", name, def, cols)
			}
		}
	})

	t.Run("lookups use their indexes", func(t *testing.T) {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("acquire: %v", err)
		}
		defer conn.Release()
		if _, err := conn.Exec(ctx, "SET enable_seqscan = off"); err != nil {
			t.Fatalf("SET: %v", err)
		}
		defer func() { _, _ = conn.Exec(ctx, "RESET enable_seqscan") }()

		cases := []struct {
			name  string
			query string
			index string
		}{
			{"latest draw of an event (REQ-T029)", `EXPLAIN SELECT id, drawn_at FROM event_team_draws WHERE event_id = $1 ORDER BY id DESC LIMIT 1`, "event_team_draws_event_id_id_idx"},
			{"members of a draw (REQ-T032)", `EXPLAIN SELECT user_id, team FROM event_team_draw_members WHERE draw_id = $1`, "event_team_draw_members_draw_id_user_id_key"},
			{"draws run by a user", `EXPLAIN SELECT id FROM event_team_draws WHERE drawn_by_user_id = $1`, "event_team_draws_drawn_by_user_id_idx"},
			{"team places of a user", `EXPLAIN SELECT draw_id FROM event_team_draw_members WHERE user_id = $1`, "event_team_draw_members_user_id_idx"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				rows, err := conn.Query(ctx, c.query, int64(1))
				if err != nil {
					t.Fatalf("explain: %v", err)
				}
				plan, err := pgx.CollectRows(rows, pgx.RowTo[string])
				if err != nil {
					t.Fatalf("collect plan: %v", err)
				}
				if !slices.ContainsFunc(plan, func(line string) bool { return strings.Contains(line, c.index) }) {
					t.Fatalf("plan does not use %s:\n%s", c.index, strings.Join(plan, "\n"))
				}
				if slices.ContainsFunc(plan, func(line string) bool { return strings.Contains(line, "Sort") }) {
					t.Fatalf("plan sorts; the index must give the order:\n%s", strings.Join(plan, "\n"))
				}
			})
		}
	})
}
