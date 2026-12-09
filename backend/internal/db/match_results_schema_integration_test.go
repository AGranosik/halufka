//go:build integration

package db

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	insertResultSQL = `INSERT INTO event_match_results (event_id, draw_id, winning_team, declared_by_user_id, declared_at)
VALUES ($1, $2, $3, $4, $5)`
	// currentResultSQL reads the row with the highest id of an event (match results spec REQ-M030).
	// The event has a current result only when that row's winning_team is not null.
	currentResultSQL = `SELECT id, draw_id, winning_team FROM event_match_results WHERE event_id = $1 ORDER BY id DESC LIMIT 1`
)

// resultDeclaredAt is the declaration time of the fixtures: after the match start (REQ-M012).
var resultDeclaredAt = eventStartsAt.Add(2 * time.Hour)

// insertResultRow inserts a result row and returns its id. A nil team is a clear (REQ-M030).
func insertResultRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, eventID, drawID int64, team any, declaredBy int64, at time.Time) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(ctx, insertResultSQL+" RETURNING id", eventID, drawID, team, declaredBy, at).Scan(&id); err != nil {
		t.Fatalf("insert result of event %d, draw %d, team %v: %v", eventID, drawID, team, err)
	}
	return id
}

// expectNotNull fails unless err is a NOT NULL violation on the named column.
func expectNotNull(t *testing.T, err error, column string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != sqlNotNullViolation || pgErr.ColumnName != column {
		t.Fatalf("error = %v, want SQLSTATE %s on column %s", err, sqlNotNullViolation, column)
	}
}

// stringRows runs a query that returns one text column and collects it.
func stringRows(ctx context.Context, t *testing.T, pool *pgxpool.Pool, sql string, args ...any) []string {
	t.Helper()
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		t.Fatalf("query %q: %v", sql, err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collect %q: %v", sql, err)
	}
	return out
}

// TestEventMatchResultsConstraints checks event_match_results (0017): match results spec
// REQ-M020, REQ-M021, REQ-M030, REQ-M043, REQ-M074, section 6, AC-M018.
func TestEventMatchResultsConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f := newEventFixture(ctx, t)
	pool := f.pool
	eventID := insertTypedEventRow(ctx, t, pool, f.roomID, 10, footballMatch, 2)
	drawID := insertDrawRow(ctx, t, pool, eventID, f.creator, drawnAt)
	execOK(ctx, t, pool, insertDrawMemberSQL, drawID, f.creator, "A")
	execOK(ctx, t, pool, insertDrawMemberSQL, drawID, f.joiner, "B")

	t.Run("a declaration, a change and a clear are each stored as a row (REQ-M030)", func(t *testing.T) {
		before := queryCount(ctx, t, pool, `SELECT count(*) FROM event_match_results WHERE event_id = $1`, eventID)
		execOK(ctx, t, pool, insertResultSQL, eventID, drawID, "A", f.creator, resultDeclaredAt)
		execOK(ctx, t, pool, insertResultSQL, eventID, drawID, "B", f.creator, resultDeclaredAt.Add(time.Minute))
		execOK(ctx, t, pool, insertResultSQL, eventID, drawID, nil, f.creator, resultDeclaredAt.Add(2*time.Minute))
		if after := queryCount(ctx, t, pool, `SELECT count(*) FROM event_match_results WHERE event_id = $1`, eventID); after != before+3 {
			t.Fatalf("result rows = %d, want %d", after, before+3)
		}
	})

	t.Run("the winning team is A, B or null; there is no other result (REQ-M020, AC-M018)", func(t *testing.T) {
		for _, team := range []string{"C", "a", "b", "", "Team A", "AB", "A ", "tie"} {
			execFails(ctx, t, pool, sqlCheckViolation, "event_match_results_winning_team_check",
				insertResultSQL, eventID, drawID, team, f.creator, resultDeclaredAt)
		}
	})

	t.Run("the current result is the row with the highest id, whatever its declared_at (REQ-M030)", func(t *testing.T) {
		first := insertResultRow(ctx, t, pool, eventID, drawID, "A", f.creator, resultDeclaredAt.Add(time.Hour))
		second := insertResultRow(ctx, t, pool, eventID, drawID, "B", f.creator, resultDeclaredAt)
		if second <= first {
			t.Fatalf("second result id %d is not above the first %d; ids must follow insert order", second, first)
		}
		var id, gotDraw int64
		var team *string
		if err := pool.QueryRow(ctx, currentResultSQL, eventID).Scan(&id, &gotDraw, &team); err != nil {
			t.Fatalf("read current result: %v", err)
		}
		if id != second || gotDraw != drawID || team == nil || *team != "B" {
			t.Fatalf("current result = id %d draw %d team %v, want id %d draw %d team B", id, gotDraw, team, second, drawID)
		}

		cleared := insertResultRow(ctx, t, pool, eventID, drawID, nil, f.creator, resultDeclaredAt)
		if err := pool.QueryRow(ctx, currentResultSQL, eventID).Scan(&id, &gotDraw, &team); err != nil {
			t.Fatalf("read current result after the clear: %v", err)
		}
		if id != cleared || team != nil {
			t.Fatalf("latest row after the clear = id %d team %v, want id %d team null (no current result, REQ-M031)", id, team, cleared)
		}
	})

	t.Run("the id is always generated (REQ-M030)", func(t *testing.T) {
		_, err := pool.Exec(ctx,
			`INSERT INTO event_match_results (id, event_id, draw_id, winning_team, declared_by_user_id, declared_at)
VALUES ($1, $2, $3, $4, $5, $6)`,
			int64(999999), eventID, drawID, "A", f.creator, resultDeclaredAt)
		expectSQLState(t, err, sqlGeneratedAlways)
	})

	t.Run("declared_at has no database default (REQ-M074, rooms ACCEPT-B10)", func(t *testing.T) {
		_, err := pool.Exec(ctx,
			`INSERT INTO event_match_results (event_id, draw_id, winning_team, declared_by_user_id) VALUES ($1, $2, $3, $4)`,
			eventID, drawID, "A", f.creator)
		expectNotNull(t, err, "declared_at")
	})

	t.Run("the event, the draw, the declarer and the time are required (section 6)", func(t *testing.T) {
		for _, c := range []struct {
			column string
			args   []any
		}{
			{"event_id", []any{nil, drawID, "A", f.creator, resultDeclaredAt}},
			{"draw_id", []any{eventID, nil, "A", f.creator, resultDeclaredAt}},
			{"declared_by_user_id", []any{eventID, drawID, "A", nil, resultDeclaredAt}},
			{"declared_at", []any{eventID, drawID, "A", f.creator, nil}},
		} {
			_, err := pool.Exec(ctx, insertResultSQL, c.args...)
			expectNotNull(t, err, c.column)
		}
	})

	t.Run("the event, the draw and the declarer must exist (events REQ-E057)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_match_results_event_id_fkey",
			insertResultSQL, int64(987654), drawID, "A", f.creator, resultDeclaredAt)
		execFails(ctx, t, pool, sqlForeignKey, "event_match_results_draw_id_fkey",
			insertResultSQL, eventID, int64(987654), "A", f.creator, resultDeclaredAt)
		execFails(ctx, t, pool, sqlForeignKey, "event_match_results_declared_by_user_id_fkey",
			insertResultSQL, eventID, drawID, "A", int64(987654), resultDeclaredAt)
	})

	t.Run("a draw and a user named by a result cannot be hard-deleted (REQ-M030, events REQ-E057)", func(t *testing.T) {
		// A draw with no members and a user with no other rows, so the only reference is the result.
		bare := insertDrawRow(ctx, t, pool, eventID, f.creator, drawnAt.Add(time.Minute))
		insertResultRow(ctx, t, pool, eventID, bare, "A", f.other, resultDeclaredAt)
		execFails(ctx, t, pool, sqlForeignKey, "event_match_results_draw_id_fkey", `DELETE FROM event_team_draws WHERE id = $1`, bare)
		execFails(ctx, t, pool, sqlForeignKey, "event_match_results_declared_by_user_id_fkey", `DELETE FROM users WHERE id = $1`, f.other)
	})

	// The application checks that the draw belongs to the event and is its latest draw, in the
	// transaction that holds the event row lock (REQ-M021, REQ-M074; section 6; plan decision C1 (a)).
	// This subtest writes such a row on purpose, to record that no database rule refuses it.
	var noDrawEvent int64
	t.Run("the database does not check that the draw belongs to the event; the application does (section 6)", func(t *testing.T) {
		noDrawEvent = insertTypedEventRow(ctx, t, pool, f.roomID, 10, footballMatch, 2)
		execOK(ctx, t, pool, insertResultSQL, noDrawEvent, drawID, "A", f.creator, resultDeclaredAt)
	})

	t.Run("an event with results cannot be hard-deleted (events REQ-E038, REQ-E057)", func(t *testing.T) {
		if noDrawEvent == 0 {
			t.Fatal("the previous subtest did not create the event")
		}
		// The event has no draw and no participation, so the only reference is the result.
		execFails(ctx, t, pool, sqlForeignKey, "event_match_results_event_id_fkey", `DELETE FROM events WHERE id = $1`, noDrawEvent)
	})

	t.Run("an event delete keeps its result rows (REQ-M043)", func(t *testing.T) {
		before := queryCount(ctx, t, pool, `SELECT count(*) FROM event_match_results WHERE event_id = $1`, eventID)
		execOK(ctx, t, pool, `UPDATE events SET deleted_at = $2 WHERE id = $1`, eventID, resultDeclaredAt)
		if after := queryCount(ctx, t, pool, `SELECT count(*) FROM event_match_results WHERE event_id = $1`, eventID); after != before || after == 0 {
			t.Fatalf("result rows after the soft delete = %d, want %d (and more than 0)", after, before)
		}
	})
}

// TestMatchResultsSchemaShape checks the columns, identity, constraints and indexes that 0017
// declares (match results spec section 6, AC-M013, AC-M018), so a change to them shows up here.
// The ON DELETE RESTRICT rule, matching key types and an index on every foreign key are also
// checked for every table by TestSchemaConformsToMigrationRules; no migration has a down step
// (TestMigrationFilesFollowRules).
func TestMatchResultsSchemaShape(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)

	t.Run("event_match_results columns, types and nullability (section 6, AC-M018)", func(t *testing.T) {
		got := stringRows(ctx, t, pool, `SELECT column_name::text || ' ' || data_type::text || ' ' || is_nullable::text
FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = 'event_match_results'
ORDER BY ordinal_position`)
		want := []string{
			"id bigint NO",
			"event_id bigint NO",
			"draw_id bigint NO",
			"winning_team text YES",
			"declared_by_user_id bigint NO",
			"declared_at timestamp with time zone NO",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("event_match_results columns = %q, want %q", got, want)
		}
	})

	t.Run("no column has a database default (REQ-M074, rooms ACCEPT-B10)", func(t *testing.T) {
		if n := queryCount(ctx, t, pool, `SELECT count(*) FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = 'event_match_results' AND column_default IS NOT NULL`); n != 0 {
			t.Fatalf("%d columns have a database default, want none", n)
		}
	})

	t.Run("the id is GENERATED ALWAYS AS IDENTITY with no CACHE option (REQ-M030, AC-M018)", func(t *testing.T) {
		var identity, generation string
		var cache, increment int64
		err := pool.QueryRow(ctx, `SELECT c.is_identity::text, c.identity_generation::text, s.seqcache, s.seqincrement
FROM information_schema.columns c
JOIN pg_sequence s ON s.seqrelid = pg_get_serial_sequence('public.event_match_results', 'id')::regclass
WHERE c.table_schema = 'public' AND c.table_name = 'event_match_results' AND c.column_name = 'id'`).
			Scan(&identity, &generation, &cache, &increment)
		if err != nil {
			t.Fatalf("read event_match_results.id identity: %v", err)
		}
		if identity != "YES" || generation != "ALWAYS" || cache != 1 || increment != 1 {
			t.Fatalf("event_match_results.id identity=%q generation=%q cache=%d increment=%d, want YES ALWAYS 1 1",
				identity, generation, cache, increment)
		}
	})

	t.Run("the constraints are the primary key, three RESTRICT foreign keys and the team check (section 6, AC-M018)", func(t *testing.T) {
		// NOT NULL is checked by the columns subtest; contype 'n' rows exist only on PostgreSQL 18 and later.
		got := stringRows(ctx, t, pool, `SELECT conname::text || ' ' || pg_get_constraintdef(oid)
FROM pg_constraint WHERE conrelid = 'public.event_match_results'::regclass AND contype <> 'n'`)
		slices.Sort(got)
		want := []string{
			"event_match_results_declared_by_user_id_fkey FOREIGN KEY (declared_by_user_id) REFERENCES users(id) ON DELETE RESTRICT",
			"event_match_results_draw_id_fkey FOREIGN KEY (draw_id) REFERENCES event_team_draws(id) ON DELETE RESTRICT",
			"event_match_results_event_id_fkey FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE RESTRICT",
			"event_match_results_pkey PRIMARY KEY (id)",
			"event_match_results_winning_team_check CHECK ((winning_team = ANY (ARRAY['A'::text, 'B'::text])))",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("constraints =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})

	t.Run("the indexes are the primary key and one index per foreign key (section 6, AC-M018)", func(t *testing.T) {
		got := stringRows(ctx, t, pool, `SELECT indexdef FROM pg_indexes
WHERE schemaname = 'public' AND tablename = 'event_match_results'`)
		slices.Sort(got)
		want := []string{
			"CREATE INDEX event_match_results_declared_by_user_id_idx ON public.event_match_results USING btree (declared_by_user_id)",
			"CREATE INDEX event_match_results_draw_id_idx ON public.event_match_results USING btree (draw_id)",
			"CREATE INDEX event_match_results_event_id_id_idx ON public.event_match_results USING btree (event_id, id)",
			"CREATE UNIQUE INDEX event_match_results_pkey ON public.event_match_results USING btree (id)",
		}
		if !slices.Equal(got, want) {
			t.Fatalf("indexes =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	})

	t.Run("no table or column stores a point count (REQ-M044, AC-M013)", func(t *testing.T) {
		// rate_limit_counters.endpoint (0007) is the only name that contains "point" without being a
		// point count: it holds the name of an HTTP endpoint. It is excluded by name, so any other
		// table or column whose name contains "point" or "score" still fails this check.
		got := stringRows(ctx, t, pool, `SELECT table_name::text || '.' || column_name::text
FROM information_schema.columns
WHERE table_schema = 'public' AND (table_name::text ~* '(point|score)' OR column_name::text ~* '(point|score)')
  AND NOT (table_name::text = 'rate_limit_counters' AND column_name::text = 'endpoint')
ORDER BY 1`)
		if len(got) != 0 {
			t.Fatalf("columns that look like a stored point count: %v, want none", got)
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
			name   string
			query  string
			index  string
			sortOK bool
		}{
			{"current result of an event (REQ-M030, REQ-M070)",
				`EXPLAIN SELECT id, draw_id, winning_team, declared_at FROM event_match_results WHERE event_id = $1 ORDER BY id DESC LIMIT 1`,
				"event_match_results_event_id_id_idx", false},
			{"results that name a draw",
				`EXPLAIN SELECT id FROM event_match_results WHERE draw_id = $1`,
				"event_match_results_draw_id_idx", false},
			{"results declared by a user",
				`EXPLAIN SELECT id FROM event_match_results WHERE declared_by_user_id = $1`,
				"event_match_results_declared_by_user_id_idx", false},
			// The reference points query (REQ-M042, REQ-M044): the current result of each football
			// match of the room that is not deleted, joined to the members of the winning team.
			// A cleared result (winning_team null) joins no member. The GROUP BY may sort.
			{"current result per event in the points of a room (REQ-M042)",
				`EXPLAIN SELECT m.user_id, count(*)
FROM events e
CROSS JOIN LATERAL (
    SELECT r.draw_id, r.winning_team FROM event_match_results r
    WHERE r.event_id = e.id ORDER BY r.id DESC LIMIT 1) cur
JOIN event_team_draw_members m ON m.draw_id = cur.draw_id AND m.team = cur.winning_team
WHERE e.room_id = $1 AND e.type = 'football_match' AND e.deleted_at IS NULL
GROUP BY m.user_id`,
				"event_match_results_event_id_id_idx", true},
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
				if !c.sortOK && slices.ContainsFunc(plan, func(line string) bool { return strings.Contains(line, "Sort") }) {
					t.Fatalf("plan sorts; the index must give the order:\n%s", strings.Join(plan, "\n"))
				}
			})
		}
	})
}
