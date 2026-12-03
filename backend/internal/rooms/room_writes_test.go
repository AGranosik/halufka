package rooms_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// checkCalls fails the test unless the membership writes of store are want, in order. The
// fake records a write only when it changes a row, so a list that has no event write shows
// that the room change left the events alone (REQ-E028 to REQ-E030).
func checkCalls(t *testing.T, store *fakeStore, want []string) {
	t.Helper()
	if got := store.callLog(); !slices.Equal(got, want) {
		t.Fatalf("writes = %q, want %q", got, want)
	}
}

// TestRoomChangesWriteOnlyTheMemberships covers REQ-E028 to REQ-E031 from the rooms side: a room
// leave, a removal and a room delete end the memberships of the room and nothing else. They write
// no event row and no participation row, so the events stay as they are, and their participants
// stop being counted only through the membership (REQ-E081).
func TestRoomChangesWriteOnlyTheMemberships(t *testing.T) {
	t.Parallel()

	t.Run("a member leaves: only the membership ends (REQ-E028)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		if err := newMembershipService(store, testNow).Leave(t.Context(), userBob, trip); err != nil {
			t.Fatalf("Leave: unexpected error: %v", err)
		}
		checkCalls(t, store, []string{fmt.Sprintf("membership room=%d user=%d reason=left", trip, userBob)})
	})

	t.Run("the creator removes a member: only the membership ends (REQ-E029)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		if err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userBob); err != nil {
			t.Fatalf("Remove: unexpected error: %v", err)
		}
		checkCalls(t, store, []string{fmt.Sprintf("membership room=%d user=%d reason=removed", trip, userBob)})
	})

	t.Run("the creator deletes the room: only the room's memberships end (REQ-E030)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		if err := newRoomService(store).Delete(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Delete: unexpected error: %v", err)
		}
		checkCalls(t, store, []string{fmt.Sprintf("room-memberships room=%d reason=room_deleted", trip)})
	})

	t.Run("a refused leave by the creator writes nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		err := newMembershipService(store, testNow).Leave(t.Context(), userAlice, trip)
		if !errors.Is(err, rooms.ErrCreatorCannotLeave) {
			t.Fatalf("Leave error = %v, want ErrCreatorCannotLeave", err)
		}
		checkCalls(t, store, nil)
	})
}
