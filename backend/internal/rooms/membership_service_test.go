package rooms_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// newMembershipService returns a MembershipService on store, with the application
// clock set to at.
func newMembershipService(store *fakeStore, at time.Time) *rooms.MembershipService {
	clock := &fakeClock{now: at}
	return rooms.NewMembershipService(store, clock.Now)
}

func TestMembershipServiceLeave(t *testing.T) {
	t.Parallel()

	t.Run("a member leaves: the membership ends as left at the clock time and the room stays (REQ-R027)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		later := testNow.Add(time.Hour)

		if err := newMembershipService(store, later).Leave(t.Context(), userBob, trip); err != nil {
			t.Fatalf("Leave: unexpected error: %v", err)
		}
		m, ok := store.latestRow(trip, userBob)
		if !ok || !m.ended || m.endReason != rooms.EndLeft {
			t.Fatalf("membership of the leaving member = %+v, want ended as left", m)
		}
		if !m.endedAt.Equal(later) {
			t.Fatalf("endedAt = %v, want the clock time %v (ACCEPT-B10)", m.endedAt, later)
		}
		if store.roomDeleted(trip) {
			t.Fatal("a member leaving deleted the room")
		}
		if got, err := newRoomService(store).List(t.Context(), userBob); err != nil || len(got) != 0 {
			t.Fatalf("List of the member after leaving = %+v, %v, want no rooms", got, err)
		}
	})

	t.Run("the creator cannot leave: creator_cannot_leave and the membership stays (REQ-R028)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		err := newMembershipService(store, testNow).Leave(t.Context(), userAlice, trip)
		if !errors.Is(err, rooms.ErrCreatorCannotLeave) {
			t.Fatalf("Leave by the creator error = %v, want ErrCreatorCannotLeave", err)
		}
		if role, ok := store.activeRole(trip, userAlice); !ok || role != rooms.RoleCreator {
			t.Fatalf("creator membership after refused leave: active=%v role=%q, want an active creator row", ok, role)
		}
	})

	t.Run("a non-member gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		err := newMembershipService(store, testNow).Leave(t.Context(), userDave, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Leave by a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a member who already left gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		svc := newMembershipService(store, testNow)

		if err := svc.Leave(t.Context(), userBob, trip); err != nil {
			t.Fatalf("first Leave: unexpected error: %v", err)
		}
		if err := svc.Leave(t.Context(), userBob, trip); !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("second Leave error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a member of a deleted room gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.markDeleted(trip)

		err := newMembershipService(store, testNow).Leave(t.Context(), userBob, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Leave of a deleted room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed write leaves the membership active (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.fault("EndMembership", errBoom)

		err := newMembershipService(store, testNow).Leave(t.Context(), userBob, trip)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Leave error = %v, want the store error", err)
		}
		if role, ok := store.activeRole(trip, userBob); !ok || role != rooms.RoleMember {
			t.Fatalf("membership after a failed leave: active=%v role=%q, want it active", ok, role)
		}
	})
}

func TestMembershipServiceRemove(t *testing.T) {
	t.Parallel()

	t.Run("the creator removes a member: access ends as removed at once (REQ-R031, REQ-R052)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedMember(trip, userCarol)
		later := testNow.Add(time.Hour)

		if err := newMembershipService(store, later).Remove(t.Context(), userAlice, trip, userBob); err != nil {
			t.Fatalf("Remove: unexpected error: %v", err)
		}
		m, ok := store.latestRow(trip, userBob)
		if !ok || !m.ended || m.endReason != rooms.EndRemoved || !m.endedAt.Equal(later) {
			t.Fatalf("membership of the removed member = %+v, want ended as removed at the clock time", m)
		}
		page, err := newRoomService(store).Page(t.Context(), userAlice, trip)
		if err != nil {
			t.Fatalf("Page after the removal: unexpected error: %v", err)
		}
		want := []rooms.MemberView{userView(userAlice, rooms.RoleCreator), userView(userCarol, rooms.RoleMember)}
		if !reflect.DeepEqual(sortMembers(page.Members), want) {
			t.Fatalf("members after the removal = %+v, want %+v", page.Members, want)
		}
		if got, err := newRoomService(store).List(t.Context(), userBob); err != nil || len(got) != 0 {
			t.Fatalf("List of the removed member = %+v, %v, want no rooms", got, err)
		}
		if _, err := newRoomService(store).Page(t.Context(), userBob, trip); !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Page of the removed member error = %v, want ErrNotFound (AC-R032)", err)
		}
	})

	t.Run("a member who is not the creator gets not_creator and nothing changes (REQ-R031)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedMember(trip, userCarol)

		err := newMembershipService(store, testNow).Remove(t.Context(), userBob, trip, userCarol)
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Remove by a member error = %v, want ErrNotCreator", err)
		}
		if role, ok := store.activeRole(trip, userCarol); !ok || role != rooms.RoleMember {
			t.Fatal("the target was removed by a member")
		}
	})

	t.Run("a member who removes the creator gets not_creator, not cannot_remove_creator (REQ-R033 step 4 before step 6)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		err := newMembershipService(store, testNow).Remove(t.Context(), userBob, trip, userAlice)
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Remove of the creator by a member error = %v, want ErrNotCreator", err)
		}
	})

	t.Run("the creator removing own user ID gets cannot_remove_creator and the room is unchanged (REQ-R072)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		before := store.snapshot()

		err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userAlice)
		if !errors.Is(err, rooms.ErrCannotRemoveCreator) {
			t.Fatalf("Remove of the creator error = %v, want ErrCannotRemoveCreator", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused removal changed the stored data")
		}
	})

	t.Run("removing a user who is not a member gets not_found (REQ-R072)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userDave)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Remove of a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("removing a soft-deleted member gets not_found and the row is not ended (REQ-R072, REQ-R074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userCarol)
		store.softDeleteUser(userCarol)

		err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userCarol)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Remove of a soft-deleted member error = %v, want ErrNotFound", err)
		}
		if m, _ := store.latestRow(trip, userCarol); m.ended {
			t.Fatalf("membership of the soft-deleted member was ended: %+v", m)
		}
	})

	t.Run("removing a member who already left gets not_found (REQ-R072)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLeft(trip, userDave)

		err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userDave)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Remove of a member who left error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a non-member caller gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		err := newMembershipService(store, testNow).Remove(t.Context(), userDave, trip, userBob)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Remove by a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a deleted room gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.markDeleted(trip)

		err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userBob)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Remove in a deleted room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed write leaves the member active (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.fault("EndMembership", errBoom)

		err := newMembershipService(store, testNow).Remove(t.Context(), userAlice, trip, userBob)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Remove error = %v, want the store error", err)
		}
		if role, ok := store.activeRole(trip, userBob); !ok || role != rooms.RoleMember {
			t.Fatal("a failed removal ended the membership")
		}
	})
}
