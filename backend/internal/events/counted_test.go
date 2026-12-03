package events_test

import (
	"errors"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// TestCountedParticipation covers REQ-E081 through the service: a participation row of a user
// whose room membership has ended, or who rejoined after the row was made, is not counted. It
// takes no seat, is not listed, and gives no creator rights (AC-E037, REQ-E019, REQ-E035,
// REQ-E039, REQ-E040, REQ-E067).
func TestCountedParticipation(t *testing.T) {
	t.Parallel()

	t.Run("a former member's seat is not counted in the seats text, and is not listed (AC-E037, REQ-E040, REQ-E067)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 2, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.setMember(userAnna, false)
		svc, _ := newService(store, testNow)

		list, err := svc.List(t.Context(), userCreator, roomLive)
		if err != nil || len(list) != 1 || list[0].ParticipantCount != 1 {
			t.Fatalf("List = %+v, %v; want the event with 1 seat taken", list, err)
		}
		page, err := svc.Page(t.Context(), userCreator, roomLive, party)
		if err != nil || page.Event.ParticipantCount != 1 || len(page.Participants) != 1 || page.Participants[0].UserID != userCreator {
			t.Fatalf("Page = %+v, %v; want 1 seat and the creator alone in the list", page, err)
		}
	})

	t.Run("a join by an active member takes the seat that a former member's row does not hold (AC-E037, REQ-E019)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 2, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.setMember(userAnna, false)
		svc, _ := newService(store, testNow)

		if got, err := svc.Join(t.Context(), userBen, roomLive, party); err != nil || !got.Joined {
			t.Fatalf("Join by Ben = %+v, %v; want joined true, because the former seat is free", got, err)
		}
		page, err := svc.Page(t.Context(), userCreator, roomLive, party)
		if err != nil || page.Event.ParticipantCount != 2 {
			t.Fatalf("Page after Ben's join = %+v, %v; want 2 of 2 seats taken", page, err)
		}
		if _, err := svc.Join(t.Context(), userAnna, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Join by Anna, who left the room, error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a former member who rejoined the room: the row from before the rejoin is not counted (REQ-E081, condition (e))", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 2, userCreator)
		store.seedJoin(party, userAnna, testNow.Add(-2*time.Hour))
		store.joinRoom(userAnna, testNow.Add(-time.Hour))
		svc, _ := newService(store, testNow)

		page, err := svc.Page(t.Context(), userCreator, roomLive, party)
		if err != nil || page.Event.ParticipantCount != 1 || len(page.Participants) != 1 {
			t.Fatalf("Page after the rejoin = %+v, %v; want 1 seat and Anna not listed", page, err)
		}
		if got, err := svc.Join(t.Context(), userBen, roomLive, party); err != nil || !got.Joined {
			t.Fatalf("Join by Ben = %+v, %v; want joined true, because Anna's old row holds no seat", got, err)
		}
	})

	t.Run("a former creator's stale creator row gives no creator rights: change, delete and remove are not_creator, leave is not_found (AC-E037, REQ-E031)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.data.parts[0].joinedAt = testNow.Add(-2 * time.Hour)
		store.joinRoom(userCreator, testNow.Add(-time.Hour))
		store.seedJoin(party, userAnna, testNow)
		svc, log := newService(store, testNow)

		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, events.EditInput{Name: strPtr("Renamed")}); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Edit by the former creator error = %v, want ErrNotCreator", err)
		}
		if err := svc.Remove(t.Context(), userCreator, roomLive, party, userAnna); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Remove by the former creator error = %v, want ErrNotCreator", err)
		}
		if err := svc.Delete(t.Context(), userCreator, roomLive, party); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Delete by the former creator error = %v, want ErrNotCreator", err)
		}
		if err := svc.Leave(t.Context(), userCreator, roomLive, party); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Leave by the former creator error = %v, want ErrNotFound", err)
		}
		page, err := svc.Page(t.Context(), userCreator, roomLive, party)
		if err != nil || page.IsCreator || page.IsParticipant {
			t.Fatalf("Page flags for the former creator = %+v, %v; want neither flag", page, err)
		}
		if e, _ := store.event(party); e.deleted {
			t.Fatal("the event was deleted by its former creator")
		}
		requireActions(t, log)
	})

	t.Run("a change of the maximum ignores a former member's seat (REQ-E035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 3, userCreator)
		store.seedJoin(party, userAnna, testNow)
		store.seedJoin(party, userBen, testNow)
		store.setMember(userAnna, false)
		svc, _ := newService(store, testNow)

		got, err := svc.Edit(t.Context(), userCreator, roomLive, party, events.EditInput{MaximumUsers: intPtr(2)})
		if err != nil || got.MaximumUsers != 2 || got.ParticipantCount != 2 {
			t.Fatalf("Edit to a maximum of 2 = %+v, %v; want saved, with the creator and Ben counted and Anna's seat ignored", got, err)
		}
	})
}
