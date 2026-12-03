package events_test

import (
	"errors"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// strPtr and intPtr return pointers to the values of an EditInput field.
func strPtr(s string) *string { return &s }
func intPtr(n int) *int       { return &n }

func TestEdit(t *testing.T) {
	t.Parallel()

	t.Run("the creator changes the name, the time and the maximum: saved, and one edit line is written (REQ-E033 to REQ-E036, REQ-E048)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, log := newService(store, testNow)
		in := events.EditInput{Name: strPtr("Late party"), StartsAt: strPtr("2026-12-03T13:00:00Z"), MaximumUsers: intPtr(8)}

		got, err := svc.Edit(t.Context(), userCreator, roomLive, party, in)
		if err != nil {
			t.Fatalf("Edit: unexpected error: %v", err)
		}
		if got.Name != "Late party" || !got.StartsAt.Equal(testNow.Add(3*time.Hour)) || got.MaximumUsers != 8 {
			t.Fatalf("Edit = %+v, want the new name, time and maximum", got)
		}
		requireActions(t, log, events.ActionEdit)
	})

	t.Run("a save that keeps the stored time is not refused when that time has passed; a new past time is validation_failed and nothing changes (REQ-E034)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", pastTime, 5, userCreator)
		svc, log := newService(store, testNow)

		keep := events.EditInput{Name: strPtr("Party!"), StartsAt: strPtr("2026-12-03T09:59:00Z")}
		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, keep); err != nil {
			t.Fatalf("Edit that keeps the stored time: unexpected error: %v", err)
		}
		past := events.EditInput{StartsAt: strPtr("2026-12-03T10:00:00Z")}
		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, past); !errors.Is(err, events.ErrValidation) {
			t.Fatalf("Edit to a time equal to now error = %v, want ErrValidation", err)
		}
		e, _ := store.event(party)
		if e.name != "Party!" {
			t.Fatalf("name after the refused edit = %q, want the saved name", e.name)
		}
		requireActions(t, log, events.ActionEdit)
	})

	t.Run("a maximum below the seat count is max_below_participants, and nothing changes (REQ-E035, REQ-E036)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.seedJoin(party, userBen, testNow)
		svc, log := newService(store, testNow)

		_, err := svc.Edit(t.Context(), userCreator, roomLive, party, events.EditInput{MaximumUsers: intPtr(2)})
		if !errors.Is(err, events.ErrMaxBelowParticipants) {
			t.Fatalf("Edit to a maximum of 2 with 3 seats error = %v, want ErrMaxBelowParticipants", err)
		}
		if rows := store.rowsOf(party, userBen); len(rows) != 1 || rows[0].ended {
			t.Fatalf("participants changed by the refused edit: %+v", rows)
		}
		requireActions(t, log)
	})

	t.Run("a member who is not the creator gets not_creator, even with an invalid maximum (REQ-E033, REQ-E076)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		svc, _ := newService(store, testNow)

		_, err := svc.Edit(t.Context(), userAnna, roomLive, party, events.EditInput{MaximumUsers: intPtr(1)})
		if !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Edit by a member error = %v, want ErrNotCreator", err)
		}
	})

	t.Run("a non-member, a former creator who is no longer a member, and a deleted event get not_found (REQ-E064, REQ-E066)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)
		in := events.EditInput{Name: strPtr("Renamed")}

		if _, err := svc.Edit(t.Context(), userOutsider, roomLive, party, in); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Edit by a non-member error = %v, want ErrNotFound", err)
		}
		store.setMember(userCreator, false)
		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, in); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Edit by the former creator error = %v, want ErrNotFound", err)
		}
		store.setMember(userCreator, true)
		store.data.events[0].deleted = true
		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, in); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Edit of a deleted event error = %v, want ErrNotFound", err)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Parallel()

	t.Run("the creator deletes the event: it is hidden, its active rows end as event_deleted, and the rows are kept (REQ-E037, REQ-E038, REQ-E077)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.seedJoin(party, userDan, testNow)
		store.softDeleteUser(userDan)
		svc, log := newService(store, testNow)

		if err := svc.Delete(t.Context(), userCreator, roomLive, party); err != nil {
			t.Fatalf("Delete: unexpected error: %v", err)
		}
		if e, _ := store.event(party); !e.deleted {
			t.Fatal("the event is not marked deleted")
		}
		if rows := store.rowsOf(party, userAnna); len(rows) != 1 || !rows[0].ended || rows[0].reason != events.EndEventDeleted {
			t.Fatalf("rows of Anna = %+v, want the joined row ended as event_deleted", rows)
		}
		if rows := store.rowsOf(party, userDan); len(rows) != 1 || rows[0].ended {
			t.Fatalf("row of the soft-deleted account = %+v, want it left alone (REQ-E032)", rows)
		}
		requireActions(t, log, events.ActionDelete)
	})

	t.Run("the delete ends every open row, a former member's uncounted row included, with the delete time as ended_at (REQ-E038, REQ-E032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.seedJoin(party, userBen, testNow.Add(-2*time.Hour))
		store.joinRoom(userBen, testNow.Add(-time.Hour))
		store.seedJoin(party, userDan, testNow)
		store.setMember(userDan, false)
		at := testNow.Add(time.Minute)
		svc, _ := newService(store, at)

		if err := svc.Delete(t.Context(), userCreator, roomLive, party); err != nil {
			t.Fatalf("Delete: unexpected error: %v", err)
		}
		for _, u := range []int64{userCreator, userAnna, userBen, userDan} {
			rows := store.rowsOf(party, u)
			if len(rows) != 1 || !rows[0].ended || rows[0].reason != events.EndEventDeleted || !rows[0].endedAt.Equal(at) {
				t.Fatalf("rows of user %d = %+v, want one row ended as event_deleted at the delete time", u, rows)
			}
		}
	})

	t.Run("a delete after the time is allowed (OQ-E56 (b))", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", pastTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		if err := svc.Delete(t.Context(), userCreator, roomLive, party); err != nil {
			t.Fatalf("Delete after the time: unexpected error: %v", err)
		}
	})

	t.Run("a member who is not the creator gets not_creator and nothing changes (REQ-E037)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		svc, log := newService(store, testNow)

		if err := svc.Delete(t.Context(), userAnna, roomLive, party); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Delete by a member error = %v, want ErrNotCreator", err)
		}
		if e, _ := store.event(party); e.deleted {
			t.Fatal("the event was deleted by a member")
		}
		requireActions(t, log)
	})

	t.Run("a non-member and a second delete get not_found (REQ-E064, REQ-E066)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		if err := svc.Delete(t.Context(), userOutsider, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Delete by a non-member error = %v, want ErrNotFound", err)
		}
		if err := svc.Delete(t.Context(), userCreator, roomLive, party); err != nil {
			t.Fatalf("first Delete: unexpected error: %v", err)
		}
		if err := svc.Delete(t.Context(), userCreator, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("second Delete error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed cascade write keeps the event live (REQ-E074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.faults["EndOpenParticipations"] = errBoom
		svc, log := newService(store, testNow)

		if err := svc.Delete(t.Context(), userCreator, roomLive, party); !errors.Is(err, errBoom) {
			t.Fatalf("Delete error = %v, want the write failure", err)
		}
		if e, _ := store.event(party); e.deleted {
			t.Fatal("the event was hidden although the cascade failed")
		}
		requireActions(t, log)
	})
}
