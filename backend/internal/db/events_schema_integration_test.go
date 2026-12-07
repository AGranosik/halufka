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

const sqlNotNullViolation = "23502"

// Times for the event fixtures. No time column has a database default, so every
// insert in these tests passes its own times.
var (
	eventCreatedAt = time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	eventStartsAt  = time.Date(2026, 12, 10, 14, 30, 0, 0, time.UTC)
)

const (
	insertRoomSQL          = `INSERT INTO rooms (name, creator_user_id, created_at) VALUES ($1, $2, $3) RETURNING id`
	insertEventSQL         = `INSERT INTO events (room_id, name, starts_at, maximum_users, created_at) VALUES ($1, $2, $3, $4, $5)`
	insertParticipationSQL = `INSERT INTO event_participations (event_id, user_id, role, joined_at, ended_at, end_reason) VALUES ($1, $2, $3, $4, $5, $6)`
)

// eventFixture is a migrated database with three users and one room that the
// first user created. The other two users have no rows in any event yet.
type eventFixture struct {
	pool    *pgxpool.Pool
	creator int64
	joiner  int64
	other   int64
	roomID  int64
}

func newEventFixture(ctx context.Context, t *testing.T) eventFixture {
	t.Helper()
	pool := migratedPool(ctx, t)
	f := eventFixture{pool: pool}
	f.creator = insertUserRow(ctx, t, pool, "evt.creator", "Eva", "Stone")
	f.joiner = insertUserRow(ctx, t, pool, "evt.joiner", "Jon", "Reed")
	f.other = insertUserRow(ctx, t, pool, "evt.other", "Oli", "Wade")
	f.roomID = insertRoomRow(ctx, t, pool, f.creator)
	return f
}

// insertRoomRow inserts a room created by creatorID and returns its id.
func insertRoomRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, creatorID int64) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(ctx, insertRoomSQL, "Quiz room", creatorID, eventCreatedAt).Scan(&id); err != nil {
		t.Fatalf("insert room: %v", err)
	}
	return id
}

// insertEventRow inserts an event at eventStartsAt in the room and returns its id.
func insertEventRow(ctx context.Context, t *testing.T, pool *pgxpool.Pool, roomID int64, name string, maximumUsers int) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(ctx, insertEventSQL+" RETURNING id", roomID, name, eventStartsAt, maximumUsers, eventCreatedAt).Scan(&id); err != nil {
		t.Fatalf("insert event %q: %v", name, err)
	}
	return id
}

// queryCount runs a count query and returns its value.
func queryCount(ctx context.Context, t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", sql, err)
	}
	return n
}

// expectSQLState fails unless err has the SQLSTATE code, whatever the constraint name.
func expectSQLState(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("error = %v, want SQLSTATE %s", err, code)
	}
}

// constraintDef returns the definition of a constraint on a table of the public schema.
func constraintDef(ctx context.Context, t *testing.T, pool *pgxpool.Pool, table, name string) string {
	t.Helper()
	var def string
	err := pool.QueryRow(ctx,
		`SELECT pg_get_constraintdef(k.oid) FROM pg_constraint k WHERE k.conrelid = $1::regclass AND k.conname = $2`,
		"public."+table, name).Scan(&def)
	if err != nil {
		t.Fatalf("read constraint %s on %s: %v", name, table, err)
	}
	return def
}

// indexDef returns the definition of an index of the public schema.
func indexDef(ctx context.Context, t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	var def string
	err := pool.QueryRow(ctx,
		`SELECT indexdef FROM pg_indexes WHERE schemaname = 'public' AND indexname = $1`, name).Scan(&def)
	if err != nil {
		t.Fatalf("read index %s: %v", name, err)
	}
	return def
}

// columnNames returns the sorted column names of a table of the public schema.
func columnNames(ctx context.Context, t *testing.T, pool *pgxpool.Pool, table string) []string {
	t.Helper()
	rows, err := pool.Query(ctx,
		`SELECT column_name::text FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1`, table)
	if err != nil {
		t.Fatalf("query columns of %s: %v", table, err)
	}
	cols, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("collect columns of %s: %v", table, err)
	}
	slices.Sort(cols)
	return cols
}

// TestEventsConstraints checks the events table (REQ-E007 to REQ-E014, REQ-E030, REQ-E038, REQ-E056, REQ-E057).
func TestEventsConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f := newEventFixture(ctx, t)
	pool, roomID := f.pool, f.roomID

	t.Run("valid events are accepted at the bounds", func(t *testing.T) {
		execOK(ctx, t, pool, insertEventSQL, roomID, "Board game night", eventStartsAt, 2, eventCreatedAt)
		execOK(ctx, t, pool, insertEventSQL, roomID, "Zoë's quiz", eventStartsAt, 50, eventCreatedAt)
		execOK(ctx, t, pool, insertEventSQL, roomID, strings.Repeat("N", 50), eventStartsAt, 10, eventCreatedAt)
	})

	t.Run("name rules are the rooms name rules (REQ-E008)", func(t *testing.T) {
		for _, c := range []struct{ desc, name string }{
			{"empty name", ""},
			{"name of 51 characters", strings.Repeat("N", 51)},
			{"leading space", " Quiz"},
			{"trailing space", "Quiz "},
			{"doubled inner space", "Quiz  night"},
			{"typographic apostrophe", "Ann’s party"},
			{"decomposed letter, not NFC", "Café night"},
		} {
			t.Run(c.desc, func(t *testing.T) {
				execFails(ctx, t, pool, sqlCheckViolation, "events_name_check", insertEventSQL,
					roomID, c.name, eventStartsAt, 10, eventCreatedAt)
			})
		}
	})

	t.Run("starts_at is at minute precision (REQ-E010)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "events_starts_at_check", insertEventSQL,
			roomID, "Quiz", time.Date(2026, 12, 10, 14, 30, 30, 0, time.UTC), 10, eventCreatedAt)
		execFails(ctx, t, pool, sqlCheckViolation, "events_starts_at_check", insertEventSQL,
			roomID, "Quiz", time.Date(2026, 12, 10, 14, 30, 0, 500_000_000, time.UTC), 10, eventCreatedAt)
		execOK(ctx, t, pool, insertEventSQL, roomID, "Quiz", eventStartsAt, 10, eventCreatedAt)
	})

	t.Run("maximum users is a whole number from 2 to 50 (REQ-E013)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "events_maximum_users_check", insertEventSQL,
			roomID, "Quiz", eventStartsAt, 1, eventCreatedAt)
		execFails(ctx, t, pool, sqlCheckViolation, "events_maximum_users_check", insertEventSQL,
			roomID, "Quiz", eventStartsAt, 51, eventCreatedAt)
	})

	t.Run("the room must exist (REQ-E056)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "events_room_id_fkey", insertEventSQL,
			int64(987654), "Quiz", eventStartsAt, 10, eventCreatedAt)
	})

	t.Run("starts_at and created_at have no database default (ACCEPT-B10)", func(t *testing.T) {
		_, err := pool.Exec(ctx,
			`INSERT INTO events (room_id, name, starts_at, maximum_users) VALUES ($1, $2, $3, $4)`,
			roomID, "Quiz", eventStartsAt, 10)
		expectSQLState(t, err, sqlNotNullViolation)
		_, err = pool.Exec(ctx,
			`INSERT INTO events (room_id, name, maximum_users, created_at) VALUES ($1, $2, $3, $4)`,
			roomID, "Quiz", 10, eventCreatedAt)
		expectSQLState(t, err, sqlNotNullViolation)
	})

	t.Run("a room with events cannot be hard-deleted (REQ-E057)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "events_room_id_fkey", `DELETE FROM rooms WHERE id = $1`, roomID)
	})

	t.Run("a soft delete sets deleted_at and keeps the row (REQ-E038)", func(t *testing.T) {
		id := insertEventRow(ctx, t, pool, roomID, "Soft quiz", 10)
		execOK(ctx, t, pool, `UPDATE events SET deleted_at = $2 WHERE id = $1`, id, eventCreatedAt)
		if n := queryCount(ctx, t, pool, `SELECT count(*) FROM events WHERE id = $1 AND deleted_at IS NOT NULL`, id); n != 1 {
			t.Fatalf("soft-deleted event rows = %d, want 1", n)
		}
	})
}

// TestEventsSchemaShape checks the columns, the indexes and the rules that the
// migrations declare, so a change to them shows up here.
func TestEventsSchemaShape(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool := migratedPool(ctx, t)

	t.Run("events columns; there is no creator column (OQ-E75 (ii))", func(t *testing.T) {
		got := columnNames(ctx, t, pool, "events")
		// type (0013) and team_size (0014) are the event types columns (event types spec section 6).
		want := []string{"created_at", "deleted_at", "id", "maximum_users", "name", "room_id", "starts_at", "team_size", "type"}
		if !slices.Equal(got, want) {
			t.Fatalf("events columns = %v, want %v", got, want)
		}
	})

	t.Run("event_participations columns", func(t *testing.T) {
		got := columnNames(ctx, t, pool, "event_participations")
		want := []string{"end_reason", "ended_at", "event_id", "id", "joined_at", "role", "user_id"}
		if !slices.Equal(got, want) {
			t.Fatalf("event_participations columns = %v, want %v", got, want)
		}
	})

	t.Run("no column of the new tables has a database default", func(t *testing.T) {
		if n := queryCount(ctx, t, pool,
			`SELECT count(*) FROM information_schema.columns
WHERE table_schema = 'public' AND table_name = ANY($1) AND column_default IS NOT NULL`,
			[]string{"events", "event_participations"}); n != 0 {
			t.Fatalf("%d columns have a database default, want none", n)
		}
	})

	t.Run("events name check is the same expression as rooms_name_check (REQ-E008)", func(t *testing.T) {
		eventsDef := constraintDef(ctx, t, pool, "events", "events_name_check")
		roomsDef := constraintDef(ctx, t, pool, "rooms", "rooms_name_check")
		if eventsDef != roomsDef {
			t.Fatalf("events_name_check = %s\nrooms_name_check = %s", eventsDef, roomsDef)
		}
	})

	t.Run("events list index serves the room page in time order (REQ-E040)", func(t *testing.T) {
		if def := indexDef(ctx, t, pool, "events_room_id_starts_at_id_idx"); !strings.Contains(def, "(room_id, starts_at, id)") {
			t.Fatalf("index definition = %s", def)
		}
	})

	t.Run("one active participation per user and event (REQ-E023)", func(t *testing.T) {
		def := indexDef(ctx, t, pool, "event_participations_one_active_key")
		for _, want := range []string{"UNIQUE INDEX", "(event_id, user_id)", "WHERE (ended_at IS NULL)"} {
			if !strings.Contains(def, want) {
				t.Fatalf("index definition = %s, want it to contain %q", def, want)
			}
		}
	})

	t.Run("one active creator row per event (REQ-E031, REQ-E079)", func(t *testing.T) {
		def := indexDef(ctx, t, pool, "event_participations_one_active_creator_key")
		for _, want := range []string{"UNIQUE INDEX", "(event_id)", "'creator'", "ended_at IS NULL"} {
			if !strings.Contains(def, want) {
				t.Fatalf("index definition = %s, want it to contain %q", def, want)
			}
		}
	})
}

// TestEventParticipationsConstraints checks the event_participations table (REQ-E005, REQ-E022, REQ-E023, REQ-E031, REQ-E057, REQ-E077).
func TestEventParticipationsConstraints(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f := newEventFixture(ctx, t)
	pool := f.pool
	eventID := insertEventRow(ctx, t, pool, f.roomID, "Board game night", 10)
	joinedAt := eventCreatedAt
	endedAt := eventCreatedAt.Add(time.Hour)

	t.Run("the creator row is accepted (REQ-E005)", func(t *testing.T) {
		execOK(ctx, t, pool, insertParticipationSQL, eventID, f.creator, "creator", joinedAt, nil, nil)
	})

	t.Run("role is creator or participant", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "event_participations_role_check", insertParticipationSQL,
			eventID, f.joiner, "owner", joinedAt, nil, nil)
	})

	t.Run("end_reason is one of the seven values (REQ-E077)", func(t *testing.T) {
		for _, reason := range []string{"left", "removed", "room_left", "room_removed", "room_deleted", "event_deleted", "room_membership_ended"} {
			execOK(ctx, t, pool, insertParticipationSQL, eventID, f.joiner, "participant", joinedAt, endedAt, reason)
		}
		execFails(ctx, t, pool, sqlCheckViolation, "event_participations_end_reason_check", insertParticipationSQL,
			eventID, f.joiner, "participant", joinedAt, endedAt, "kicked")
	})

	t.Run("ended_at and end_reason are both set or both null", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "event_participations_ended_check", insertParticipationSQL,
			eventID, f.joiner, "participant", joinedAt, endedAt, nil)
		execFails(ctx, t, pool, sqlCheckViolation, "event_participations_ended_check", insertParticipationSQL,
			eventID, f.joiner, "participant", joinedAt, nil, "left")
	})

	t.Run("ended_at is not before joined_at", func(t *testing.T) {
		execFails(ctx, t, pool, sqlCheckViolation, "event_participations_ended_at_check", insertParticipationSQL,
			eventID, f.joiner, "participant", joinedAt, joinedAt.Add(-time.Minute), "left")
		execOK(ctx, t, pool, insertParticipationSQL, eventID, f.joiner, "participant", joinedAt, joinedAt, "left")
	})

	t.Run("one active row per user and event (REQ-E023)", func(t *testing.T) {
		execOK(ctx, t, pool, insertParticipationSQL, eventID, f.joiner, "participant", joinedAt, nil, nil)
		execFails(ctx, t, pool, sqlUniqueViolation, "event_participations_one_active_key", insertParticipationSQL,
			eventID, f.joiner, "participant", joinedAt, nil, nil)
	})

	t.Run("a user who left may join again (REQ-E022)", func(t *testing.T) {
		execOK(ctx, t, pool,
			`UPDATE event_participations SET ended_at = $3, end_reason = 'left' WHERE event_id = $1 AND user_id = $2 AND ended_at IS NULL`,
			eventID, f.joiner, endedAt)
		execOK(ctx, t, pool, insertParticipationSQL, eventID, f.joiner, "participant", endedAt, nil, nil)
	})

	t.Run("one active creator row per event (REQ-E031, REQ-E079)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlUniqueViolation, "event_participations_one_active_creator_key", insertParticipationSQL,
			eventID, f.other, "creator", joinedAt, nil, nil)
	})

	t.Run("event and user must exist (REQ-E057)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_participations_event_id_fkey", insertParticipationSQL,
			int64(987654), f.other, "participant", joinedAt, nil, nil)
		execFails(ctx, t, pool, sqlForeignKey, "event_participations_user_id_fkey", insertParticipationSQL,
			eventID, int64(987654), "participant", joinedAt, nil, nil)
	})

	t.Run("a user with participations cannot be hard-deleted (REQ-E057)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_participations_user_id_fkey", `DELETE FROM users WHERE id = $1`, f.joiner)
	})

	t.Run("an event with participations cannot be hard-deleted (REQ-E038)", func(t *testing.T) {
		execFails(ctx, t, pool, sqlForeignKey, "event_participations_event_id_fkey", `DELETE FROM events WHERE id = $1`, eventID)
	})
}
