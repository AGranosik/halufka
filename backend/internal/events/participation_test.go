package events_test

import (
	"errors"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

func TestLeave(t *testing.T) {
	t.Parallel()

	t.Run("a participant leaves: the row ends as left, the event is kept, and one leave line is written (REQ-E024, REQ-E077, REQ-E048)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		svc, log := newService(store, testNow)

		if err := svc.Leave(t.Context(), userAnna, roomLive, party); err != nil {
			t.Fatalf("Leave: unexpected error: %v", err)
		}
		rows := store.rowsOf(party, userAnna)
		if len(rows) != 1 || !rows[0].ended || rows[0].reason != events.EndLeft {
			t.Fatalf("rows of Anna = %+v, want one row ended as left", rows)
		}
		if _, ok := store.event(party); !ok {
			t.Fatal("the event is gone after a leave")
		}
		requireActions(t, log, events.ActionLeave)
	})

	t.Run("the creator cannot leave, at any time, and nothing changes (REQ-E025, OQ-E55 (a))", func(t *testing.T) {
		t.Parallel()
		for name, startsAt := range map[string]time.Time{"before the time": futureTime, "after the time": pastTime} {
			store := newFakeStore()
			party := store.seedEvent("Party", startsAt, 5, userCreator)
			svc, log := newService(store, testNow)

			if err := svc.Leave(t.Context(), userCreator, roomLive, party); !errors.Is(err, events.ErrCreatorCannotLeave) {
				t.Fatalf("%s: Leave by the creator error = %v, want ErrCreatorCannotLeave", name, err)
			}
			if rows := store.rowsOf(party, userCreator); len(rows) != 1 || rows[0].ended {
				t.Fatalf("%s: creator row = %+v, want the active row kept", name, rows)
			}
			requireActions(t, log)
		}
	})

	t.Run("a user who is not a current participant gets not_found (REQ-E024, OQ-E49 (1))", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedEnded(party, userBen, events.EndRemoved)
		svc, _ := newService(store, testNow)

		for _, u := range []int64{userBen, userCara} {
			if err := svc.Leave(t.Context(), u, roomLive, party); !errors.Is(err, events.ErrNotFound) {
				t.Fatalf("Leave by user %d, who is not a current participant: error = %v, want ErrNotFound", u, err)
			}
		}
	})

	t.Run("a participant who is not the creator cannot leave after the time, and a time equal to now counts as passed (REQ-E024, OQ-E49 (2), OQ-E55 (b))", func(t *testing.T) {
		t.Parallel()
		for name, startsAt := range map[string]time.Time{"after the time": pastTime, "equal to now": testNow} {
			store := newFakeStore()
			party := store.seedEvent("Party", startsAt, 5, userCreator)
			store.seedJoin(party, userAnna, testNow.Add(-time.Hour))
			svc, log := newService(store, testNow)

			if err := svc.Leave(t.Context(), userAnna, roomLive, party); !errors.Is(err, events.ErrEventPassed) {
				t.Fatalf("%s: Leave error = %v, want ErrEventPassed", name, err)
			}
			if rows := store.rowsOf(party, userAnna); len(rows) != 1 || rows[0].ended {
				t.Fatalf("%s: rows of Anna = %+v, want the active row unchanged", name, rows)
			}
			requireActions(t, log)
		}
	})

	t.Run("a non-member gets not_found (REQ-E016)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		if err := svc.Leave(t.Context(), userOutsider, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Leave by a non-member error = %v, want ErrNotFound", err)
		}
	})
}

func TestRemove(t *testing.T) {
	t.Parallel()

	t.Run("the creator removes a participant: the row ends as removed, and the room membership does not change (REQ-E026, REQ-E077)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		svc, log := newService(store, testNow)

		if err := svc.Remove(t.Context(), userCreator, roomLive, party, userAnna); err != nil {
			t.Fatalf("Remove: unexpected error: %v", err)
		}
		rows := store.rowsOf(party, userAnna)
		if len(rows) != 1 || !rows[0].ended || rows[0].reason != events.EndRemoved {
			t.Fatalf("rows of Anna = %+v, want one row ended as removed", rows)
		}
		if !store.isMember(userAnna) {
			t.Fatal("the room membership of the removed participant changed")
		}
		requireActions(t, log, events.ActionRemove)
		if log.entries[0].TargetUserID != userAnna {
			t.Fatalf("log target = %d, want %d", log.entries[0].TargetUserID, userAnna)
		}
	})

	t.Run("a participant who is not the creator gets not_creator, and nothing changes (REQ-E026)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.seedJoin(party, userBen, testNow)
		svc, _ := newService(store, testNow)

		if err := svc.Remove(t.Context(), userAnna, roomLive, party, userBen); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Remove by a participant error = %v, want ErrNotCreator", err)
		}
		if rows := store.rowsOf(party, userBen); len(rows) != 1 || rows[0].ended {
			t.Fatalf("rows of Ben = %+v, want the active row kept", rows)
		}
	})

	t.Run("the creator cannot remove own participation, at any time (REQ-E027, OQ-E62 (a))", func(t *testing.T) {
		t.Parallel()
		for name, startsAt := range map[string]time.Time{"before the time": futureTime, "after the time": pastTime} {
			store := newFakeStore()
			party := store.seedEvent("Party", startsAt, 5, userCreator)
			svc, _ := newService(store, testNow)

			if err := svc.Remove(t.Context(), userCreator, roomLive, party, userCreator); !errors.Is(err, events.ErrCannotRemoveCreator) {
				t.Fatalf("%s: self-removal error = %v, want ErrCannotRemoveCreator", name, err)
			}
			if rows := store.rowsOf(party, userCreator); len(rows) != 1 || rows[0].ended {
				t.Fatalf("%s: creator row = %+v, want it unchanged", name, rows)
			}
		}
	})

	t.Run("removing a user who is not a current participant gets not_found, including a left or deleted one (REQ-E065, OQ-E57)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedEnded(party, userBen, events.EndLeft)
		store.seedJoin(party, userDan, testNow)
		store.softDeleteUser(userDan)
		svc, _ := newService(store, testNow)

		for _, target := range []int64{userCara, userBen, userDan} {
			if err := svc.Remove(t.Context(), userCreator, roomLive, party, target); !errors.Is(err, events.ErrNotFound) {
				t.Fatalf("Remove of user %d error = %v, want ErrNotFound", target, err)
			}
		}
		if rows := store.rowsOf(party, userDan); len(rows) != 1 || rows[0].ended {
			t.Fatalf("row of the soft-deleted participant = %+v, want it left alone", rows)
		}
	})

	t.Run("a removal after the time, or at a time equal to now, is event_passed, and nothing changes (REQ-E026, OQ-E56 (a), OQ-E63 (a))", func(t *testing.T) {
		t.Parallel()
		for name, startsAt := range map[string]time.Time{"after the time": pastTime, "equal to now": testNow} {
			store := newFakeStore()
			party := store.seedEvent("Party", startsAt, 5, userCreator)
			store.seedJoin(party, userAnna, testNow.Add(-time.Hour))
			svc, log := newService(store, testNow)

			if err := svc.Remove(t.Context(), userCreator, roomLive, party, userAnna); !errors.Is(err, events.ErrEventPassed) {
				t.Fatalf("%s: Remove error = %v, want ErrEventPassed", name, err)
			}
			if rows := store.rowsOf(party, userAnna); len(rows) != 1 || rows[0].ended {
				t.Fatalf("%s: rows of Anna = %+v, want the active row unchanged", name, rows)
			}
			requireActions(t, log)
		}
	})

	t.Run("a former creator who is no longer a member gets not_found; once the creator has left the room nobody manages the event (REQ-E031, REQ-E066)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.setMember(userCreator, false)
		store.seedJoin(party, userBen, testNow)
		svc, _ := newService(store, testNow)

		if err := svc.Remove(t.Context(), userCreator, roomLive, party, userBen); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Remove by the former creator error = %v, want ErrNotFound", err)
		}
		if err := svc.Remove(t.Context(), userAnna, roomLive, party, userBen); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Remove by an active member after the creator left error = %v, want ErrNotCreator", err)
		}
	})

	t.Run("a non-member gets not_found (REQ-E066)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		svc, _ := newService(store, testNow)

		if err := svc.Remove(t.Context(), userOutsider, roomLive, party, userAnna); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Remove by a non-member error = %v, want ErrNotFound", err)
		}
	})
}
