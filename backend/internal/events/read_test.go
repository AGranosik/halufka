package events_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

func TestList(t *testing.T) {
	t.Parallel()

	t.Run("an active member sees the live events in time order, then ID, with seats that exclude soft-deleted accounts (REQ-E032, REQ-E039, REQ-E040)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		late := store.seedEvent("Late", futureTime.Add(2*time.Hour), 5, userCreator)
		early := store.seedEvent("Early", futureTime, 5, userCreator)
		tie := store.seedEvent("Tie", futureTime.Add(2*time.Hour), 5, userCreator)
		store.seedJoin(early, userAnna, testNow)
		store.seedJoin(early, userBen, testNow)
		store.softDeleteUser(userBen)
		hidden := store.seedEvent("Hidden", futureTime, 5, userCreator)
		store.data.events[len(store.data.events)-1].deleted = true
		svc, _ := newService(store, testNow)

		got, err := svc.List(t.Context(), userAnna, roomLive)
		if err != nil {
			t.Fatalf("List: unexpected error: %v", err)
		}
		var ids []int64
		for _, e := range got {
			ids = append(ids, e.ID)
		}
		if want := []int64{early, late, tie}; !reflect.DeepEqual(ids, want) {
			t.Fatalf("event IDs = %v, want %v (hidden %d not shown)", ids, want, hidden)
		}
		if got[0].ParticipantCount != 2 {
			t.Fatalf("seats of Early = %d, want 2 (creator and Anna; Ben's account is deleted)", got[0].ParticipantCount)
		}
	})

	t.Run("a user who is not an active member gets not_found (REQ-E039)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		if _, err := svc.List(t.Context(), userOutsider, roomLive); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("List by a non-member error = %v, want ErrNotFound", err)
		}
	})
}

func TestPage(t *testing.T) {
	t.Parallel()

	t.Run("the participant list has the creator first, then join time, then user ID; the flags are for the caller (REQ-E067, OQ-E71)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.seedJoin(party, userDan, testNow.Add(-time.Minute))
		store.seedJoin(party, userBen, testNow)
		store.seedJoin(party, userAnna, testNow)
		svc, _ := newService(store, testNow)

		page, err := svc.Page(t.Context(), userAnna, roomLive, party)
		if err != nil {
			t.Fatalf("Page: unexpected error: %v", err)
		}
		var order []int64
		for _, p := range page.Participants {
			order = append(order, p.UserID)
		}
		if want := []int64{userCreator, userDan, userAnna, userBen}; !reflect.DeepEqual(order, want) {
			t.Fatalf("participant order = %v, want %v", order, want)
		}
		if page.Participants[0].Role != events.RoleCreator || page.Participants[1].Login != "dan" {
			t.Fatalf("participants = %+v, want the creator first and the login of each", page.Participants)
		}
		if page.IsCreator || !page.IsParticipant {
			t.Fatalf("flags for Anna = creator %v, participant %v; want false and true", page.IsCreator, page.IsParticipant)
		}
		if page.Event.ParticipantCount != 4 {
			t.Fatalf("ParticipantCount = %d, want 4", page.Event.ParticipantCount)
		}
	})

	t.Run("the creator sees isCreator, and a member who is not a participant sees neither flag (REQ-E039)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		owner, err := svc.Page(t.Context(), userCreator, roomLive, party)
		if err != nil || !owner.IsCreator || !owner.IsParticipant {
			t.Fatalf("Page for the creator = %+v, %v; want both flags", owner, err)
		}
		other, err := svc.Page(t.Context(), userBen, roomLive, party)
		if err != nil || other.IsCreator || other.IsParticipant {
			t.Fatalf("Page for a non-participant member = %+v, %v; want no flag", other, err)
		}
	})

	t.Run("a deleted event, an event of another room and a non-member get not_found (REQ-E039, REQ-E064)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.data.events[0].deleted = true
		svc, _ := newService(store, testNow)

		if _, err := svc.Page(t.Context(), userAnna, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Page of a deleted event error = %v, want ErrNotFound", err)
		}
		live := store.seedEvent("Live", futureTime, 5, userCreator)
		if _, err := svc.Page(t.Context(), userOutsider, roomLive, live); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Page by a non-member error = %v, want ErrNotFound", err)
		}
	})
}
