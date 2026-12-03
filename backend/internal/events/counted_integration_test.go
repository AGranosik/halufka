//go:build integration

package events_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// partRow is one stored participation row, as the tests read it back.
type partRow struct {
	role     string
	joinedAt time.Time
	endedAt  *time.Time
	reason   *string
}

// insertMembership stores a membership row of userID in roomID, joined at joinedAt, and ended
// as left at endedAt when it is set (REQ-R077).
func insertMembership(t *testing.T, pool *pgxpool.Pool, roomID, userID int64, joinedAt time.Time, endedAt *time.Time) {
	t.Helper()
	var reason *string
	if endedAt != nil {
		left := "left"
		reason = &left
	}
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO room_memberships (room_id, user_id, role, joined_at, ended_at, end_reason)
		 VALUES ($1, $2, 'member', $3, $4, $5)`,
		roomID, userID, joinedAt, endedAt, reason); err != nil {
		t.Fatalf("insert membership of %d: %v", userID, err)
	}
}

// endMembership ends the active membership of userID in roomID as left, as a room leave does.
func endMembership(t *testing.T, pool *pgxpool.Pool, roomID, userID int64, at time.Time) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE room_memberships SET ended_at = $3, end_reason = 'left'
		 WHERE room_id = $1 AND user_id = $2 AND ended_at IS NULL`,
		roomID, userID, at); err != nil {
		t.Fatalf("end membership of %d: %v", userID, err)
	}
}

// insertEventRow stores a live event of roomID, and returns its ID.
func insertEventRow(t *testing.T, pool *pgxpool.Pool, roomID int64, name string) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(t.Context(),
		`INSERT INTO events (room_id, name, starts_at, maximum_users, created_at)
		 VALUES ($1, $2, $3, 5, $4) RETURNING id`,
		roomID, name, dbNow.Add(24*time.Hour), dbNow).Scan(&id); err != nil {
		t.Fatalf("insert event %q: %v", name, err)
	}
	return id
}

// insertRow stores a participation row as given, with ended_at and end_reason when they are set.
func insertRow(t *testing.T, pool *pgxpool.Pool, eventID, userID int64, role string, joinedAt time.Time, endedAt *time.Time, reason *string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO event_participations (event_id, user_id, role, joined_at, ended_at, end_reason)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		eventID, userID, role, joinedAt, endedAt, reason); err != nil {
		t.Fatalf("insert participation of %d: %v", userID, err)
	}
}

// readRows returns every participation row of userID in eventID, in insertion order.
func readRows(t *testing.T, pool *pgxpool.Pool, eventID, userID int64) []partRow {
	t.Helper()
	rows, err := pool.Query(t.Context(),
		`SELECT role, joined_at, ended_at, end_reason FROM event_participations
		 WHERE event_id = $1 AND user_id = $2 ORDER BY id`, eventID, userID)
	if err != nil {
		t.Fatalf("reading participations of %d: %v", userID, err)
	}
	defer rows.Close()
	var out []partRow
	for rows.Next() {
		var r partRow
		if err := rows.Scan(&r.role, &r.joinedAt, &r.endedAt, &r.reason); err != nil {
			t.Fatalf("scanning participation: %v", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading participations: %v", err)
	}
	return out
}

// seatsOf returns the seat count of eventID from the store, as the transaction counts it.
func seatsOf(t *testing.T, s *events.PostgresStore, eventID int64) int {
	t.Helper()
	var seats int
	inTx(t, s, func(tx events.Tx) error {
		var err error
		seats, err = tx.Seats(t.Context(), eventID)
		return err
	})
	return seats
}

// TestCountedParticipationOnPostgres covers REQ-E081 on the real tables: each condition of a
// counted participation is checked by a case that breaks it alone. The creator's seat is
// always counted, so a case that counts the user has two seats.
func TestCountedParticipationOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	s := events.NewPostgresStore(pool)
	creator := insertUser(t, pool, 500)
	earlier := dbNow.Add(-time.Hour)
	ended := dbNow

	cases := []struct {
		name           string
		memberJoined   time.Time
		memberEnded    *time.Time
		rowJoined      time.Time
		rowEnded       *time.Time
		roomDeleted    bool
		accountDeleted bool
		seats          int
	}{
		{name: "an open row of an active member is counted", memberJoined: memberSince, rowJoined: dbNow, seats: 2},
		{name: "an ended row is not counted (REQ-E077)", memberJoined: memberSince, rowJoined: dbNow, rowEnded: &ended, seats: 1},
		{name: "the room membership has ended (REQ-E081, condition (b))", memberJoined: memberSince, memberEnded: &ended, rowJoined: dbNow, seats: 1},
		{name: "the account is soft-deleted (REQ-E081, condition (c))", memberJoined: memberSince, rowJoined: dbNow, accountDeleted: true, seats: 1},
		{name: "the room is deleted, so no seat is counted (REQ-E081, condition (d))", memberJoined: memberSince, rowJoined: dbNow, roomDeleted: true, seats: 0},
		{name: "the row was joined before the current membership (REQ-E081, condition (e))", memberJoined: earlier, rowJoined: dbNow.Add(-2 * time.Hour), seats: 1},
		{name: "the row was joined at the time of the current membership (REQ-E081, condition (e))", memberJoined: dbNow, rowJoined: dbNow, seats: 2},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			user := insertUser(t, pool, 510+i)
			room := seedRoom(t, pool, fmt.Sprintf("Counted %d", i), creator)
			insertMembership(t, pool, room, user, c.memberJoined, c.memberEnded)
			ev := insertEventRow(t, pool, room, "Party")
			insertRow(t, pool, ev, creator, "creator", dbNow, nil, nil)
			var reason *string
			if c.rowEnded != nil {
				left := "left"
				reason = &left
			}
			insertRow(t, pool, ev, user, "participant", c.rowJoined, c.rowEnded, reason)
			if c.roomDeleted {
				if _, err := pool.Exec(t.Context(), `UPDATE rooms SET deleted_at = $2 WHERE id = $1`, room, dbNow); err != nil {
					t.Fatalf("delete room: %v", err)
				}
			}
			if c.accountDeleted {
				softDeleteUser(t, pool, user)
			}

			if got := seatsOf(t, s, ev); got != c.seats {
				t.Fatalf("seats = %d, want %d", got, c.seats)
			}
			var listed int
			inTx(t, s, func(tx events.Tx) error {
				parts, err := tx.Participants(t.Context(), ev)
				listed = len(parts)
				return err
			})
			if listed != c.seats {
				t.Fatalf("participants listed = %d, want %d, the same count as the seats", listed, c.seats)
			}
		})
	}
}

// joinSetup is the state of a former member's join: a creator and a participant, who joined
// at the earlier time t1 under a membership that then ended and was joined again at dbNow-1h.
// The participant's row is therefore not counted (REQ-E081, condition (e)).
type joinSetup struct {
	pool    *pgxpool.Pool
	room    int64
	creator int64
	member  int64
	event   int64
	t1      time.Time
}

// newRejoinSetup builds joinSetup in a fresh database. The event has the given maximum, and the
// creator and the member joined it at t1 through a service on the clock t1.
func newRejoinSetup(t *testing.T, maximum int) joinSetup {
	t.Helper()
	pool := migratedPool(t, 10)
	ctx := t.Context()
	creator := insertUser(t, pool, 700)
	member := insertUser(t, pool, 701)
	room := seedRoom(t, pool, "Rejoin", creator, member)
	t1 := dbNow.Add(-2 * time.Hour)
	early := events.NewService(events.NewPostgresStore(pool), func() time.Time { return t1 }, nil)
	ev, err := early.Create(ctx, creator, room, events.CreateInput{Name: "Rejoin", StartsAt: "2026-12-04T10:00:00Z", MaximumUsers: maximum})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := early.Join(ctx, member, room, ev.ID); err != nil {
		t.Fatalf("Join at t1: %v", err)
	}
	endMembership(t, pool, room, member, dbNow.Add(-90*time.Minute))
	insertMembership(t, pool, room, member, dbNow.Add(-time.Hour), nil)
	return joinSetup{pool: pool, room: room, creator: creator, member: member, event: ev.ID, t1: t1}
}

// TestJoinClosesAnUncountedRowOnPostgres covers REQ-E082 on the real tables: a join by a former
// member closes her uncounted open row with room_membership_ended, at the join time, and adds
// the new row at the same time, in one transaction.
func TestJoinClosesAnUncountedRowOnPostgres(t *testing.T) {
	t.Parallel()
	setup := newRejoinSetup(t, 5)
	ctx := t.Context()
	svc := events.NewService(events.NewPostgresStore(setup.pool), func() time.Time { return dbNow }, nil)

	got, err := svc.Join(ctx, setup.member, setup.room, setup.event)
	if err != nil || !got.Joined {
		t.Fatalf("Join by the former member = %+v, %v; want joined true", got, err)
	}
	rows := readRows(t, setup.pool, setup.event, setup.member)
	if len(rows) != 2 {
		t.Fatalf("rows of the member = %+v, want the old row kept and one new row", rows)
	}
	old, added := rows[0], rows[1]
	if old.endedAt == nil || !old.endedAt.Equal(dbNow) || old.reason == nil || *old.reason != "room_membership_ended" {
		t.Fatalf("old row = %+v, want ended at the join time as room_membership_ended", old)
	}
	if added.endedAt != nil || added.role != "participant" || !added.joinedAt.Equal(dbNow) {
		t.Fatalf("new row = %+v, want an open participant row joined at the join time", added)
	}
	page, err := svc.Page(ctx, setup.creator, setup.room, setup.event)
	if err != nil || page.Event.ParticipantCount != 2 {
		t.Fatalf("Page after the join = %+v, %v; want 2 seats", page, err)
	}
}

// TestRefusedJoinLeavesUncountedRowOpenOnPostgres covers REQ-E082 and REQ-E074 on the real
// tables: a join refused as full changes nothing, so the former member's old row stays open.
func TestRefusedJoinLeavesUncountedRowOpenOnPostgres(t *testing.T) {
	t.Parallel()
	setup := newRejoinSetup(t, 2)
	ctx := t.Context()
	s := events.NewPostgresStore(setup.pool)
	// The member's old row is not counted, so the creator and one other user fill the event.
	other := insertUser(t, setup.pool, 702)
	insertMembership(t, setup.pool, setup.room, other, memberSince, nil)
	if _, err := events.NewService(s, func() time.Time { return setup.t1.Add(30 * time.Minute) }, nil).Join(ctx, other, setup.room, setup.event); err != nil {
		t.Fatalf("Join by the other user: %v", err)
	}
	svc := events.NewService(s, func() time.Time { return dbNow }, nil)

	if _, err := svc.Join(ctx, setup.member, setup.room, setup.event); !errors.Is(err, events.ErrEventFull) {
		t.Fatalf("Join by the former member error = %v, want ErrEventFull", err)
	}
	rows := readRows(t, setup.pool, setup.event, setup.member)
	if len(rows) != 1 || rows[0].endedAt != nil || rows[0].reason != nil {
		t.Fatalf("rows of the former member = %+v, want the old row open and unchanged", rows)
	}
}

// TestEventDeleteEndsEveryOpenRowOnPostgres covers REQ-E038 and REQ-E032 on the real tables: an
// event delete ends every open row of every account that is not soft-deleted, counted or not,
// with event_deleted and the delete time as ended_at. A soft-deleted account's row is left alone.
func TestEventDeleteEndsEveryOpenRowOnPostgres(t *testing.T) {
	t.Parallel()
	setup := newRejoinSetup(t, 5)
	ctx := t.Context()
	pool := setup.pool
	gone := insertUser(t, pool, 703)
	insertMembership(t, pool, setup.room, gone, memberSince, nil)
	if _, err := events.NewService(events.NewPostgresStore(pool), func() time.Time { return setup.t1 }, nil).Join(ctx, gone, setup.room, setup.event); err != nil {
		t.Fatalf("Join by the account that is deleted later: %v", err)
	}
	softDeleteUser(t, pool, gone)
	svc := events.NewService(events.NewPostgresStore(pool), func() time.Time { return dbNow }, nil)

	if err := svc.Delete(ctx, setup.creator, setup.room, setup.event); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	for _, u := range []int64{setup.creator, setup.member} {
		rows := readRows(t, pool, setup.event, u)
		last := rows[len(rows)-1]
		if last.endedAt == nil || !last.endedAt.Equal(dbNow) || last.reason == nil || *last.reason != "event_deleted" {
			t.Fatalf("open row of user %d = %+v, want ended as event_deleted at the delete time", u, last)
		}
	}
	if rows := readRows(t, pool, setup.event, gone); len(rows) != 1 || rows[0].endedAt != nil {
		t.Fatalf("row of the soft-deleted account = %+v, want it left alone (REQ-E032)", rows)
	}
	if at := eventDeletedAtOf(t, pool, setup.event); at == nil || !at.Equal(dbNow) {
		t.Fatalf("deleted_at of the event = %v, want the delete time", at)
	}
}

// eventDeletedAtOf returns the deleted_at of the event, or nil for a live event.
func eventDeletedAtOf(t *testing.T, pool *pgxpool.Pool, eventID int64) *time.Time {
	t.Helper()
	var at *time.Time
	if err := pool.QueryRow(t.Context(), `SELECT deleted_at FROM events WHERE id = $1`, eventID).Scan(&at); err != nil {
		t.Fatalf("reading deleted_at of event %d: %v", eventID, err)
	}
	return at
}
