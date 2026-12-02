package rooms_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// newJoinService returns a JoinService on store, with the application clock set to at.
func newJoinService(store *fakeStore, at time.Time) *rooms.JoinService {
	clock := &fakeClock{now: at}
	return rooms.NewJoinService(store, clock.Now)
}

// fillRoom adds extra active members to the room, from user ID firstID on.
func fillRoom(store *fakeStore, roomID, firstID int64, extra int) {
	store.addUsers(firstID, extra)
	for i := range int64(extra) {
		store.seedMember(roomID, firstID+i)
	}
}

// membershipRows counts every membership row of the user in the room, ended or not (REQ-R077).
func membershipRows(store *fakeStore, roomID, userID int64) int {
	n := 0
	for _, m := range store.data.memberships {
		if m.roomID == roomID && m.userID == userID {
			n++
		}
	}
	return n
}

func TestJoinServiceCheck(t *testing.T) {
	t.Parallel()

	t.Run("a valid link shows the room and that the user is not a member; nothing changes (REQ-R002)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		before := store.snapshot()

		got, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil {
			t.Fatalf("Check: unexpected error: %v", err)
		}
		want := rooms.LinkRoom{RoomID: trip, RoomName: "Trip", IsMember: false}
		if got != want {
			t.Fatalf("Check = %+v, want %+v", got, want)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("Check changed the stored data")
		}
	})

	t.Run("a current member sees IsMember true (REQ-R016)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Check(t.Context(), userBob, newTestToken(t, 0x44))
		if err != nil {
			t.Fatalf("Check: unexpected error: %v", err)
		}
		if !got.IsMember {
			t.Fatal("IsMember = false for a current member, want true")
		}
	})

	t.Run("a malformed token gets ErrMalformedToken and nothing changes (REQ-R076)", func(t *testing.T) {
		t.Parallel()
		malformed := map[string]string{
			"empty":                "",
			"too short":            strings.Repeat("A", 42),
			"too long":             strings.Repeat("A", 44),
			"outside the alphabet": strings.Repeat("A", 42) + "+",
			"padding":              strings.Repeat("A", 42) + "=",
			"unused bits not zero": strings.Repeat("A", 42) + "B",
			"whitespace inside":    strings.Repeat("A", 20) + " " + strings.Repeat("A", 22),
		}
		for name, token := range malformed {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				store := newFakeStore()
				trip := store.seedRoom("Trip", userAlice)
				before := store.snapshot()

				_, err := newJoinService(store, testNow).Check(t.Context(), userDave, token)
				if !errors.Is(err, rooms.ErrMalformedToken) {
					t.Fatalf("Check error = %v, want ErrMalformedToken", err)
				}
				if !store.roomKept(trip) || !reflect.DeepEqual(store.snapshot(), before) {
					t.Fatal("a malformed token changed the stored data")
				}
			})
		}
	})

	t.Run("a well-formed token that matches no link gets invitation_not_valid (REQ-R076)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.seedRoom("Trip", userAlice)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x55))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Check error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a revoked link gets invitation_not_valid (REQ-R032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), true)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Check error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("an expired link gets invitation_not_valid (REQ-R011, REQ-R032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-8*24*time.Hour), false)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Check error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a link at the instant it expires is not active (REQ-R011)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-7*24*time.Hour), false)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Check error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a link to a deleted room gets invitation_not_valid (REQ-R051, REQ-R032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		store.markDeleted(trip)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Check error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a removed member gets invitation_not_valid for a link created before the removal (REQ-R031)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userDave, testNow.Add(-time.Hour))
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-2*time.Hour), false)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Check error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a removed member sees a link created after the removal as valid (REQ-R031)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userDave, testNow.Add(-time.Hour))
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-30*time.Minute), false)

		got, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil {
			t.Fatalf("Check: unexpected error: %v", err)
		}
		if got.IsMember || got.RoomID != trip {
			t.Fatalf("Check = %+v, want the room, not a member", got)
		}
	})

	t.Run("a failed read is not reported as an invalid link", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.fault("InvitationByHash", errBoom)

		_, err := newJoinService(store, testNow).Check(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, errBoom) {
			t.Fatalf("Check error = %v, want the read failure", err)
		}
		if errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatal("a read failure was reported as invitation_not_valid")
		}
	})
}

func TestJoinServiceJoin(t *testing.T) {
	t.Parallel()

	t.Run("a non-member joins at once: a member row is added at the clock time (REQ-R002, REQ-R007, REQ-R017, REQ-R077)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil {
			t.Fatalf("Join: unexpected error: %v", err)
		}
		want := rooms.JoinResult{RoomID: trip, RoomName: "Trip", Joined: true}
		if got != want {
			t.Fatalf("Join = %+v, want %+v", got, want)
		}
		m, ok := store.latestRow(trip, userDave)
		if !ok || m.ended || m.role != rooms.RoleMember || !m.joinedAt.Equal(testNow) {
			t.Fatalf("membership row = %+v, want an active member row joined at %v", m, testNow)
		}
	})

	t.Run("a current member opening a valid link: Joined false, no row added (REQ-R016)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		before := store.snapshot()

		got, err := newJoinService(store, testNow).Join(t.Context(), userBob, newTestToken(t, 0x44))
		if err != nil {
			t.Fatalf("Join: unexpected error: %v", err)
		}
		if got.Joined || got.RoomID != trip {
			t.Fatalf("Join = %+v, want the room with Joined false", got)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a join by a current member changed the stored data")
		}
	})

	t.Run("a room of 50 members refuses a new member with room_full (REQ-R025)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		fillRoom(store, trip, 100, 49)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		before := store.snapshot()

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrRoomFull) {
			t.Fatalf("Join error = %v, want ErrRoomFull", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused join changed the stored data")
		}
	})

	t.Run("the 50th member can still join (REQ-R025)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		fillRoom(store, trip, 100, 48)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil || !got.Joined {
			t.Fatalf("Join = %+v, %v, want joined", got, err)
		}
		if n := len(store.data.members(trip)); n != rooms.MaxMembersPerRoom {
			t.Fatalf("active members = %d, want %d", n, rooms.MaxMembersPerRoom)
		}
	})

	t.Run("a current member of a full room gets Joined false, not room_full (REQ-R016, REQ-R025)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		fillRoom(store, trip, 100, 48)
		store.seedMember(trip, userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userBob, newTestToken(t, 0x44))
		if err != nil || got.Joined {
			t.Fatalf("Join = %+v, %v, want Joined false and no error", got, err)
		}
	})

	t.Run("a soft-deleted member does not count toward the 50 seats (REQ-R074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		fillRoom(store, trip, 100, 48)
		store.addUsers(200, 1)
		store.seedMember(trip, 200)
		store.softDeleteUser(200)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil || !got.Joined {
			t.Fatalf("Join = %+v, %v, want joined: the soft-deleted member is not counted", got, err)
		}
	})

	t.Run("a user in 20 rooms is refused with room_limit_reached and nothing changes (REQ-R026)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, rooms.MaxRoomsPerUser)
		trip := store.seedRoom("Trip", userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		before := store.snapshot()

		_, err := newJoinService(store, testNow).Join(t.Context(), userAlice, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrRoomLimitReached) {
			t.Fatalf("Join error = %v, want ErrRoomLimitReached", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused join changed the stored data")
		}
	})

	t.Run("a user in 19 rooms can join the 20th (REQ-R026)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, rooms.MaxRoomsPerUser-1)
		trip := store.seedRoom("Trip", userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userAlice, newTestToken(t, 0x44))
		if err != nil || !got.Joined {
			t.Fatalf("Join = %+v, %v, want joined", got, err)
		}
	})

	t.Run("a room left, and a deleted room, do not count toward the 20 rooms (REQ-R026)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, rooms.MaxRoomsPerUser-1)
		left := store.seedRoom("Left", userBob)
		store.seedLeft(left, userAlice)
		gone := store.seedRoom("Gone", userAlice)
		store.markDeleted(gone)
		trip := store.seedRoom("Trip", userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userAlice, newTestToken(t, 0x44))
		if err != nil || !got.Joined {
			t.Fatalf("Join = %+v, %v, want joined", got, err)
		}
	})

	t.Run("a full room is checked before the 20 rooms: room_full (REQ-R079)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userDave, rooms.MaxRoomsPerUser)
		trip := store.seedRoom("Trip", userAlice)
		fillRoom(store, trip, 100, 49)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrRoomFull) {
			t.Fatalf("Join error = %v, want ErrRoomFull", err)
		}
	})

	t.Run("a rejoin after leaving adds a new row and keeps the earlier one (REQ-R077, REQ-R069)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLeft(trip, userDave)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil || !got.Joined {
			t.Fatalf("Join = %+v, %v, want joined", got, err)
		}
		if n := membershipRows(store, trip, userDave); n != 2 {
			t.Fatalf("membership rows of the rejoined user = %d, want 2", n)
		}
		if role, ok := store.activeRole(trip, userDave); !ok || role != rooms.RoleMember {
			t.Fatalf("active membership after rejoin: active=%v role=%q", ok, role)
		}
	})

	t.Run("a removed member gets invitation_not_valid for a link created before the removal, and no row is added (REQ-R031, REQ-R032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userDave, testNow.Add(-time.Hour))
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-2*time.Hour), false)
		before := store.snapshot()

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Join error = %v, want ErrInvitationNotValid", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a refused join changed the stored data")
		}
	})

	t.Run("a removed member joins with a link created after the removal (REQ-R031)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userDave, testNow.Add(-time.Hour))
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-30*time.Minute), false)

		got, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil || !got.Joined {
			t.Fatalf("Join = %+v, %v, want joined", got, err)
		}
	})

	t.Run("a member removed earlier and joined again is still refused by a link created before the removal (REQ-R031, section 6 rule)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedRemoved(trip, userDave, testNow.Add(-time.Hour))
		store.seedMember(trip, userDave)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-2*time.Hour), false)

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Join error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a malformed token gets ErrMalformedToken and no row is added (REQ-R076)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		before := store.snapshot()

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, strings.Repeat("A", 42)+"=")
		if !errors.Is(err, rooms.ErrMalformedToken) {
			t.Fatalf("Join error = %v, want ErrMalformedToken", err)
		}
		if !store.roomKept(trip) || !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a malformed token changed the stored data")
		}
	})

	t.Run("a revoked link gets invitation_not_valid and no row is added (REQ-R032)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), true)

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Join error = %v, want ErrInvitationNotValid", err)
		}
		if _, ok := store.activeRole(trip, userDave); ok {
			t.Fatal("a membership was added for a revoked link")
		}
	})

	t.Run("a well-formed token that matches no link gets invitation_not_valid (REQ-R076)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.seedRoom("Trip", userAlice)

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x55))
		if !errors.Is(err, rooms.ErrInvitationNotValid) {
			t.Fatalf("Join error = %v, want ErrInvitationNotValid", err)
		}
	})

	t.Run("a failed insert changes nothing (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		store.fault("InsertMembership", errBoom)
		before := store.snapshot()

		_, err := newJoinService(store, testNow).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if !errors.Is(err, errBoom) {
			t.Fatalf("Join error = %v, want the write failure", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a failed join changed the stored data")
		}
	})

	t.Run("a join that hits the active-row unique index is a no-change join: Joined false, no error, no log entry (REQ-R016, REQ-R077)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		store.fault("InsertMembership", rooms.ErrAlreadyActiveMember)
		before := store.snapshot()
		l := &capturingLogger{}

		got, err := newLoggedJoinService(store, l).Join(t.Context(), userDave, newTestToken(t, 0x44))
		if err != nil {
			t.Fatalf("Join: unexpected error: %v", err)
		}
		want := rooms.JoinResult{RoomID: trip, RoomName: "Trip", Joined: false}
		if got != want {
			t.Fatalf("Join = %+v, want %+v", got, want)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("the duplicate join changed the stored data")
		}
		checkEntries(t, l)
	})
}
