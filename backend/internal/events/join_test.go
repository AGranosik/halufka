package events_test

import (
	"errors"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// pastTime is one minute before testNow, on a minute boundary.
var pastTime = testNow.Add(-time.Minute)

func TestJoin(t *testing.T) {
	t.Parallel()

	t.Run("an active member who is not a participant joins at once: a row is added and one join line is written (REQ-E015, REQ-E017, REQ-E022, REQ-E048)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, log := newService(store, testNow)

		got, err := svc.Join(t.Context(), userBen, roomLive, party)
		if err != nil {
			t.Fatalf("Join: unexpected error: %v", err)
		}
		if !got.Joined || got.EventID != party || got.Name != "Party" {
			t.Fatalf("Join = %+v, want joined true for the event", got)
		}
		rows := store.rowsOf(party, userBen)
		if len(rows) != 1 || rows[0].role != events.RoleParticipant || rows[0].ended {
			t.Fatalf("rows of Ben = %+v, want one active participant row", rows)
		}
		requireActions(t, log, events.ActionJoin)
	})

	t.Run("a current participant gets joined false with no row and no line, even when the event is full or passed (REQ-E063)", func(t *testing.T) {
		t.Parallel()
		for name, startsAt := range map[string]time.Time{"full, future": futureTime, "full, passed": pastTime} {
			store := newFakeStore()
			party := store.seedEvent("Party", startsAt, 2, userCreator)
			store.seedJoin(party, userAnna, testNow)
			svc, log := newService(store, testNow)

			got, err := svc.Join(t.Context(), userAnna, roomLive, party)
			if err != nil || got.Joined {
				t.Fatalf("%s: Join by a current participant = %+v, %v; want joined false and no error", name, got, err)
			}
			if rows := store.rowsOf(party, userAnna); len(rows) != 1 {
				t.Fatalf("%s: rows of Anna = %d, want the one row kept", name, len(rows))
			}
			requireActions(t, log)
		}
	})

	t.Run("a full event refuses the join with event_full, and no row is added (REQ-E018)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 2, userCreator)
		store.seedJoin(party, userAnna, testNow)
		svc, log := newService(store, testNow)

		_, err := svc.Join(t.Context(), userBen, roomLive, party)
		if !errors.Is(err, events.ErrEventFull) {
			t.Fatalf("Join to a full event error = %v, want ErrEventFull", err)
		}
		if rows := store.rowsOf(party, userBen); len(rows) != 0 {
			t.Fatalf("rows of Ben = %d, want none", len(rows))
		}
		requireActions(t, log)
	})

	t.Run("a passed event refuses with event_passed, also when it is full (REQ-E020, OQ-E47 (a))", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", pastTime, 2, userCreator)
		store.seedJoin(party, userAnna, testNow.Add(-time.Hour))
		svc, _ := newService(store, testNow)

		if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, events.ErrEventPassed) {
			t.Fatalf("Join to a full, passed event error = %v, want ErrEventPassed", err)
		}
	})

	t.Run("a time equal to now, to the minute, counts as passed (REQ-E020, OQ-E48 (a))", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", testNow, 5, userCreator)
		svc, _ := newService(store, testNow)

		if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, events.ErrEventPassed) {
			t.Fatalf("Join at the event's minute error = %v, want ErrEventPassed", err)
		}
	})

	t.Run("a removed participant gets not_found and no row is added (REQ-E021)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedEnded(party, userBen, events.EndRemoved)
		svc, _ := newService(store, testNow)

		if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Join by a removed participant error = %v, want ErrNotFound", err)
		}
		if rows := store.rowsOf(party, userBen); len(rows) != 1 {
			t.Fatalf("rows of Ben = %d, want only the removed row", len(rows))
		}
	})

	t.Run("a participant who left joins again: a new row, and the earlier row is kept (REQ-E022, REQ-E023)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedEnded(party, userBen, events.EndLeft)
		svc, _ := newService(store, testNow)

		if got, err := svc.Join(t.Context(), userBen, roomLive, party); err != nil || !got.Joined {
			t.Fatalf("rejoin = %+v, %v; want joined true", got, err)
		}
		rows := store.rowsOf(party, userBen)
		if len(rows) != 2 || !rows[0].ended || rows[0].reason != events.EndLeft || rows[1].ended {
			t.Fatalf("rows of Ben = %+v, want the left row kept and one new active row", rows)
		}
	})

	t.Run("a soft-deleted participant does not hold a seat (REQ-E032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 2, userCreator)
		store.seedJoin(party, userBen, testNow)
		store.softDeleteUser(userBen)
		svc, _ := newService(store, testNow)

		if got, err := svc.Join(t.Context(), userAnna, roomLive, party); err != nil || !got.Joined {
			t.Fatalf("Join with a deleted account holding a seat = %+v, %v; want joined true", got, err)
		}
	})

	t.Run("a former creator who rejoined the room joins as an ordinary participant, and is no creator (REQ-E079, REQ-E031, REQ-E082)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.data.parts[0].joinedAt = testNow.Add(-2 * time.Hour)
		store.joinRoom(userCreator, testNow.Add(-time.Hour))
		svc, _ := newService(store, testNow)

		if got, err := svc.Join(t.Context(), userCreator, roomLive, party); err != nil || !got.Joined {
			t.Fatalf("rejoin of the former creator = %+v, %v; want joined true", got, err)
		}
		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, events.EditInput{}); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Edit by the former creator error = %v, want ErrNotCreator", err)
		}
	})

	t.Run("a former member who rejoins closes her uncounted row with room_membership_ended, then joins at the same time (REQ-E082, REQ-E022)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userBen, testNow.Add(-2*time.Hour))
		store.joinRoom(userBen, testNow.Add(-time.Hour))
		svc, log := newService(store, testNow)

		got, err := svc.Join(t.Context(), userBen, roomLive, party)
		if err != nil || !got.Joined {
			t.Fatalf("Join by the rejoined member = %+v, %v; want joined true", got, err)
		}
		rows := store.rowsOf(party, userBen)
		if len(rows) != 2 {
			t.Fatalf("rows of Ben = %+v, want the old row kept and one new row", rows)
		}
		old, added := rows[0], rows[1]
		if !old.ended || old.reason != events.EndRoomMembershipEnded || !old.endedAt.Equal(testNow) {
			t.Fatalf("old row = %+v, want ended as room_membership_ended at the join time", old)
		}
		if added.ended || added.role != events.RoleParticipant || !added.joinedAt.Equal(testNow) {
			t.Fatalf("new row = %+v, want an open participant row joined at the join time", added)
		}
		requireActions(t, log, events.ActionJoin)
	})

	t.Run("a refused join by a former member changes nothing: her uncounted row stays open (REQ-E082)", func(t *testing.T) {
		t.Parallel()
		for name, tc := range map[string]struct {
			startsAt time.Time
			want     error
		}{
			"full":   {startsAt: futureTime, want: events.ErrEventFull},
			"passed": {startsAt: pastTime, want: events.ErrEventPassed},
		} {
			store := newFakeStore()
			party := store.seedEvent("Party", tc.startsAt, 2, userCreator)
			store.seedJoin(party, userAnna, testNow)
			store.seedJoin(party, userBen, testNow.Add(-2*time.Hour))
			store.joinRoom(userBen, testNow.Add(-time.Hour))
			svc, log := newService(store, testNow)

			if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, tc.want) {
				t.Fatalf("%s: Join error = %v, want %v", name, err, tc.want)
			}
			rows := store.rowsOf(party, userBen)
			if len(rows) != 1 || rows[0].ended {
				t.Fatalf("%s: rows of Ben = %+v, want the old row open and unchanged", name, rows)
			}
			requireActions(t, log)
		}
	})

	t.Run("a failed insert after the close rolls the close back: the old row stays open (REQ-E074, REQ-E082)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userBen, testNow.Add(-2*time.Hour))
		store.joinRoom(userBen, testNow.Add(-time.Hour))
		store.fault("InsertParticipation", errBoom)
		svc, log := newService(store, testNow)

		if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, errBoom) {
			t.Fatalf("Join error = %v, want the write failure", err)
		}
		rows := store.rowsOf(party, userBen)
		if len(rows) != 1 || rows[0].ended {
			t.Fatalf("rows of Ben = %+v, want the old row open and unchanged", rows)
		}
		requireActions(t, log)
	})

	t.Run("a non-member and a deleted event get not_found (REQ-E016, REQ-E064)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		if _, err := svc.Join(t.Context(), userOutsider, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Join by a non-member error = %v, want ErrNotFound", err)
		}
		store.data.events[0].deleted = true
		if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Join to a deleted event error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed row write changes nothing (REQ-E074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.fault("InsertParticipation", errBoom)
		svc, log := newService(store, testNow)

		if _, err := svc.Join(t.Context(), userBen, roomLive, party); !errors.Is(err, errBoom) {
			t.Fatalf("Join error = %v, want the write failure", err)
		}
		if rows := store.rowsOf(party, userBen); len(rows) != 0 {
			t.Fatalf("rows of Ben after the failed join = %d, want none", len(rows))
		}
		requireActions(t, log)
	})
}
