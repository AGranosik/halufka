//go:build integration

package events_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// endReasonOf returns the end reason of the latest participation row of userID in eventID,
// as it is stored, and "" for a row that has no end.
func endReasonOf(t *testing.T, pool *pgxpool.Pool, eventID, userID int64) string {
	t.Helper()
	var reason *string
	if err := pool.QueryRow(t.Context(),
		`SELECT end_reason FROM event_participations WHERE event_id = $1 AND user_id = $2 ORDER BY id DESC LIMIT 1`,
		eventID, userID).Scan(&reason); err != nil {
		t.Fatalf("reading end reason: %v", err)
	}
	if reason == nil {
		return ""
	}
	return *reason
}

// TestEventLeaveAndRoomLeaveRace covers AC-E034 and REQ-E080 for the two orders that the lock
// makes deterministic: the first commit sets the end reason, and the second action changes
// nothing.
func TestEventLeaveAndRoomLeaveRace(t *testing.T) {
	t.Parallel()

	t.Run("the event leave commits first: the room leave writes no end for the event", func(t *testing.T) {
		t.Parallel()
		pool := migratedPool(t, 10)
		clock := func() time.Time { return dbNow }
		creator := insertUser(t, pool, 200)
		bob := insertUser(t, pool, 201)
		room := seedRoom(t, pool, "Order one", creator, bob)
		svc := events.NewService(events.NewPostgresStore(pool), clock, nil)
		ev, err := svc.Create(t.Context(), creator, room, events.CreateInput{Name: "Race", StartsAt: "2026-12-04T10:00:00Z", MaximumUsers: 5})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := svc.Join(t.Context(), bob, room, ev.ID); err != nil {
			t.Fatalf("Join: %v", err)
		}

		if err := svc.Leave(t.Context(), bob, room, ev.ID); err != nil {
			t.Fatalf("event Leave: %v", err)
		}
		members := rooms.NewMembershipService(rooms.NewPostgresStore(pool), clock)
		if err := members.Leave(t.Context(), bob, room); err != nil {
			t.Fatalf("room Leave: %v", err)
		}
		if got := endReasonOf(t, pool, ev.ID, bob); got != "left" {
			t.Fatalf("end reason of Bob's participation = %q, want left (the first commit)", got)
		}
	})

	t.Run("the room leave commits first: the event leave is not_found", func(t *testing.T) {
		t.Parallel()
		pool := migratedPool(t, 10)
		clock := func() time.Time { return dbNow }
		creator := insertUser(t, pool, 202)
		bob := insertUser(t, pool, 203)
		room := seedRoom(t, pool, "Order two", creator, bob)
		svc := events.NewService(events.NewPostgresStore(pool), clock, nil)
		ev, err := svc.Create(t.Context(), creator, room, events.CreateInput{Name: "Race", StartsAt: "2026-12-04T10:00:00Z", MaximumUsers: 5})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := svc.Join(t.Context(), bob, room, ev.ID); err != nil {
			t.Fatalf("Join: %v", err)
		}

		members := rooms.NewMembershipService(rooms.NewPostgresStore(pool), clock)
		if err := members.Leave(t.Context(), bob, room); err != nil {
			t.Fatalf("room Leave: %v", err)
		}
		if err := svc.Leave(t.Context(), bob, room, ev.ID); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("event Leave after the room leave error = %v, want ErrNotFound", err)
		}
		// The room leave writes nothing to the event, so Bob's row stays open (REQ-E028, AC-E034).
		if got := endReasonOf(t, pool, ev.ID, bob); got != "" {
			t.Fatalf("end reason of Bob's participation = %q, want none: the row stays open", got)
		}
	})
}

// eventRowsJSON returns the events and participation rows as JSON text, in ID order. Two
// snapshots are equal when no row of the event tables changed between them.
func eventRowsJSON(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	var out []string
	for _, query := range []string{
		`SELECT to_jsonb(e)::text FROM events e ORDER BY e.id`,
		`SELECT to_jsonb(p)::text FROM event_participations p ORDER BY p.id`,
	} {
		rows, err := pool.Query(t.Context(), query)
		if err != nil {
			t.Fatalf("reading event rows: %v", err)
		}
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				rows.Close()
				t.Fatalf("scanning event row: %v", err)
			}
			out = append(out, s)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("reading event rows: %v", err)
		}
		rows.Close()
	}
	return out
}

// TestRoomChangesWriteNothingToEventsOnPostgres covers REQ-E028 to REQ-E030 and AC-E012 and
// AC-E013 on the real tables: a room leave, a removal and a room delete write no event row and
// no participation row. The event stays, and its participants are not counted once the room
// change has ended their membership (REQ-E081).
func TestRoomChangesWriteNothingToEventsOnPostgres(t *testing.T) {
	t.Parallel()
	clock := func() time.Time { return dbNow }
	setup := func(t *testing.T) (*pgxpool.Pool, int64, int64, int64, int64) {
		t.Helper()
		pool := migratedPool(t, 10)
		creator := insertUser(t, pool, 820)
		bob := insertUser(t, pool, 821)
		room := seedRoom(t, pool, "Room changes", creator, bob)
		early := events.NewService(events.NewPostgresStore(pool), func() time.Time { return dbNow.Add(-2 * time.Hour) }, nil)
		ev, err := early.Create(t.Context(), creator, room, events.CreateInput{Name: "Party", StartsAt: "2026-12-04T10:00:00Z", MaximumUsers: 5})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := early.Join(t.Context(), bob, room, ev.ID); err != nil {
			t.Fatalf("Join: %v", err)
		}
		return pool, room, creator, bob, ev.ID
	}

	t.Run("a member leaves the room: no event row changes, the event is kept, and the leaver is not counted (REQ-E028, REQ-E081)", func(t *testing.T) {
		t.Parallel()
		pool, room, creator, bob, ev := setup(t)
		before := eventRowsJSON(t, pool)

		if err := rooms.NewMembershipService(rooms.NewPostgresStore(pool), clock).Leave(t.Context(), bob, room); err != nil {
			t.Fatalf("room Leave: %v", err)
		}
		if after := eventRowsJSON(t, pool); !slices.Equal(before, after) {
			t.Fatal("the room leave changed an event or participation row")
		}
		page, err := events.NewService(events.NewPostgresStore(pool), clock, nil).Page(t.Context(), creator, room, ev)
		if err != nil || page.Event.ParticipantCount != 1 || len(page.Participants) != 1 {
			t.Fatalf("Page after the room leave = %+v, %v; want the event with the creator alone counted", page, err)
		}
	})

	t.Run("the creator removes a member from the room: no event row changes (REQ-E029, REQ-E081)", func(t *testing.T) {
		t.Parallel()
		pool, room, creator, bob, ev := setup(t)
		before := eventRowsJSON(t, pool)

		if err := rooms.NewMembershipService(rooms.NewPostgresStore(pool), clock).Remove(t.Context(), creator, room, bob); err != nil {
			t.Fatalf("room Remove: %v", err)
		}
		if after := eventRowsJSON(t, pool); !slices.Equal(before, after) {
			t.Fatal("the removal changed an event or participation row")
		}
		page, err := events.NewService(events.NewPostgresStore(pool), clock, nil).Page(t.Context(), creator, room, ev)
		if err != nil || page.Event.ParticipantCount != 1 {
			t.Fatalf("Page after the removal = %+v, %v; want the creator alone counted", page, err)
		}
	})

	t.Run("the creator deletes the room: no event row changes, the event is not hidden, and the room's events are not shown (REQ-E030, AC-E013)", func(t *testing.T) {
		t.Parallel()
		pool, room, creator, _, ev := setup(t)
		before := eventRowsJSON(t, pool)

		if err := rooms.NewRoomService(rooms.NewPostgresStore(pool), clock).Delete(t.Context(), creator, room); err != nil {
			t.Fatalf("room Delete: %v", err)
		}
		if after := eventRowsJSON(t, pool); !slices.Equal(before, after) {
			t.Fatal("the room delete changed an event or participation row")
		}
		if at := eventDeletedAtOf(t, pool, ev); at != nil {
			t.Fatalf("deleted_at of the event = %v after the room delete, want none", at)
		}
		if _, err := events.NewService(events.NewPostgresStore(pool), clock, nil).List(t.Context(), creator, room); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("List of the deleted room error = %v, want ErrNotFound", err)
		}
	})
}

// TestEventLifecycleOnPostgres runs the event actions of the spec through the real store:
// create, join, read, remove, leave, edit and delete, with the refusals that each step needs.
func TestEventLifecycleOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	ctx := t.Context()
	clock := func() time.Time { return dbNow }
	creator := insertUser(t, pool, 300)
	anna := insertUser(t, pool, 301)
	ben := insertUser(t, pool, 302)
	room := seedRoom(t, pool, "Lifecycle", creator, anna, ben)
	svc := events.NewService(events.NewPostgresStore(pool), clock, nil)

	ev, err := svc.Create(ctx, creator, room, events.CreateInput{Name: "Lifecycle", StartsAt: "2026-12-04T10:00:00Z", MaximumUsers: 3})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.Join(ctx, anna, room, ev.ID); err != nil {
		t.Fatalf("Join by Anna: %v", err)
	}
	if got, err := svc.Join(ctx, anna, room, ev.ID); err != nil || got.Joined {
		t.Fatalf("second Join by Anna = %+v, %v; want joined false", got, err)
	}
	page, err := svc.Page(ctx, ben, room, ev.ID)
	if err != nil || page.Event.ParticipantCount != 2 || len(page.Participants) != 2 || page.Participants[0].UserID != creator {
		t.Fatalf("Page for Ben = %+v, %v; want two seats and the creator first", page, err)
	}
	list, err := svc.List(ctx, ben, room)
	if err != nil || len(list) != 1 || list[0].ParticipantCount != 2 {
		t.Fatalf("List = %+v, %v; want the event with two seats", list, err)
	}
	if err := svc.Remove(ctx, creator, room, ev.ID, anna); err != nil {
		t.Fatalf("Remove of Anna: %v", err)
	}
	if got := endReasonOf(t, pool, ev.ID, anna); got != "removed" {
		t.Fatalf("end reason of Anna = %q, want removed", got)
	}
	if _, err := svc.Join(ctx, anna, room, ev.ID); !errors.Is(err, events.ErrNotFound) {
		t.Fatalf("rejoin of the removed Anna error = %v, want ErrNotFound", err)
	}
	if _, err := svc.Join(ctx, ben, room, ev.ID); err != nil {
		t.Fatalf("Join by Ben: %v", err)
	}
	if err := svc.Leave(ctx, ben, room, ev.ID); err != nil {
		t.Fatalf("Leave by Ben: %v", err)
	}
	if err := svc.Leave(ctx, creator, room, ev.ID); !errors.Is(err, events.ErrCreatorCannotLeave) {
		t.Fatalf("Leave by the creator error = %v, want ErrCreatorCannotLeave", err)
	}

	maximum := 1
	if _, err := svc.Edit(ctx, creator, room, ev.ID, events.EditInput{MaximumUsers: &maximum}); !errors.Is(err, events.ErrValidation) {
		t.Fatalf("Edit to a maximum of 1 error = %v, want ErrValidation", err)
	}
	if err := svc.Delete(ctx, creator, room, ev.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Page(ctx, creator, room, ev.ID); !errors.Is(err, events.ErrNotFound) {
		t.Fatalf("Page of the deleted event error = %v, want ErrNotFound", err)
	}
	if got := endReasonOf(t, pool, ev.ID, creator); got != "event_deleted" {
		t.Fatalf("end reason of the creator = %q, want event_deleted", got)
	}
}
