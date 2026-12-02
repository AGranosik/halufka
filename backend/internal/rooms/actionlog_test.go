package rooms_test

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// capturingLogger records every entry it is given, in order.
type capturingLogger struct {
	entries []rooms.ActionEntry
}

// LogAction records the entry.
func (l *capturingLogger) LogAction(_ context.Context, e rooms.ActionEntry) {
	l.entries = append(l.entries, e)
}

// wantEntry is the entry of a successful action at testNow.
func wantEntry(userID int64, action rooms.Action, roomID int64) rooms.ActionEntry {
	return rooms.ActionEntry{UserID: userID, Action: action, RoomID: roomID, At: testNow}
}

// wantRemoval is the entry of a successful removal of targetUserID by userID at testNow.
func wantRemoval(userID, roomID, targetUserID int64) rooms.ActionEntry {
	e := wantEntry(userID, rooms.ActionRemoveMember, roomID)
	e.TargetUserID = targetUserID
	return e
}

// checkEntries fails the test unless the logger recorded exactly want, in order.
func checkEntries(t *testing.T, l *capturingLogger, want ...rooms.ActionEntry) {
	t.Helper()
	if len(want) == 0 && len(l.entries) == 0 {
		return
	}
	if !reflect.DeepEqual(l.entries, want) {
		t.Fatalf("log entries = %+v, want %+v", l.entries, want)
	}
}

// newLoggedRoomService returns a RoomService that logs to l, with the clock at testNow.
func newLoggedRoomService(store *fakeStore, l *capturingLogger) *rooms.RoomService {
	clock := &fakeClock{now: testNow}
	return rooms.NewRoomService(store, clock.Now, rooms.WithActionLogger(l))
}

// newLoggedMembershipService returns a MembershipService that logs to l, with the clock at testNow.
func newLoggedMembershipService(store *fakeStore, l *capturingLogger) *rooms.MembershipService {
	clock := &fakeClock{now: testNow}
	return rooms.NewMembershipService(store, clock.Now, rooms.WithActionLogger(l))
}

// newLoggedInvitationService returns an InvitationService that logs to l, with the clock at testNow.
// Its random source yields the tokens of newTestToken(t, 0x11), then 0x22, then 0x33.
func newLoggedInvitationService(store *fakeStore, l *capturingLogger) *rooms.InvitationService {
	clock := &fakeClock{now: testNow}
	return rooms.NewInvitationService(store, clock.Now, tokenSource(0x11, 0x22, 0x33), testBaseAddress, rooms.WithActionLogger(l))
}

// newLoggedJoinService returns a JoinService that logs to l, with the clock at testNow.
func newLoggedJoinService(store *fakeStore, l *capturingLogger) *rooms.JoinService {
	clock := &fakeClock{now: testNow}
	return rooms.NewJoinService(store, clock.Now, rooms.WithActionLogger(l))
}

func TestActionLogOneEntryPerSuccessfulAction(t *testing.T) {
	t.Parallel()

	t.Run("create a room logs create_room with the user, the new room and the clock time (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		l := &capturingLogger{}

		out, err := newLoggedRoomService(store, l).Create(t.Context(), userAlice, "Trip")
		if err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userAlice, rooms.ActionCreateRoom, out.ID))
	})

	t.Run("rename a room logs rename_room (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		l := &capturingLogger{}

		if _, err := newLoggedRoomService(store, l).Rename(t.Context(), userAlice, trip, "Trips"); err != nil {
			t.Fatalf("Rename: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userAlice, rooms.ActionRenameRoom, trip))
	})

	t.Run("delete a room logs delete_room (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		l := &capturingLogger{}

		if err := newLoggedRoomService(store, l).Delete(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Delete: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userAlice, rooms.ActionDeleteRoom, trip))
	})

	t.Run("leave a room logs leave_room (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		l := &capturingLogger{}

		if err := newLoggedMembershipService(store, l).Leave(t.Context(), userBob, trip); err != nil {
			t.Fatalf("Leave: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userBob, rooms.ActionLeaveRoom, trip))
	})

	t.Run("remove a member logs remove_member with the creator as the user and the removed user as the target (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		l := &capturingLogger{}

		if err := newLoggedMembershipService(store, l).Remove(t.Context(), userAlice, trip, userBob); err != nil {
			t.Fatalf("Remove: unexpected error: %v", err)
		}
		checkEntries(t, l, wantRemoval(userAlice, trip, userBob))
	})

	t.Run("create an invitation link logs create_invitation, also when it replaces a link (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		l := &capturingLogger{}

		if _, err := newLoggedInvitationService(store, l).Create(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userAlice, rooms.ActionCreateInvitation, trip))
	})

	t.Run("revoke an active link logs revoke_invitation (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		l := &capturingLogger{}

		if err := newLoggedInvitationService(store, l).Revoke(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Revoke: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userAlice, rooms.ActionRevokeInvitation, trip))
	})

	t.Run("a join by a non-member logs join_room (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		l := &capturingLogger{}

		if _, err := newLoggedJoinService(store, l).Join(t.Context(), userDave, newTestToken(t, 0x44)); err != nil {
			t.Fatalf("Join: unexpected error: %v", err)
		}
		checkEntries(t, l, wantEntry(userDave, rooms.ActionJoinRoom, trip))
	})
}

// TestActionLogTargetUserIDOnlyOnRemoveMember runs the other successful actions in one room
// and removes a member in the middle: only the remove_member entry carries a target.
func TestActionLogTargetUserIDOnlyOnRemoveMember(t *testing.T) {
	t.Parallel()

	store := newFakeStore()
	trip := store.seedRoom("Trip", userAlice)
	store.seedMember(trip, userBob)
	store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
	l := &capturingLogger{}

	if _, err := newLoggedJoinService(store, l).Join(t.Context(), userDave, newTestToken(t, 0x44)); err != nil {
		t.Fatalf("Join: unexpected error: %v", err)
	}
	if err := newLoggedMembershipService(store, l).Leave(t.Context(), userBob, trip); err != nil {
		t.Fatalf("Leave: unexpected error: %v", err)
	}
	if _, err := newLoggedRoomService(store, l).Rename(t.Context(), userAlice, trip, "Trips"); err != nil {
		t.Fatalf("Rename: unexpected error: %v", err)
	}
	if err := newLoggedInvitationService(store, l).Revoke(t.Context(), userAlice, trip); err != nil {
		t.Fatalf("Revoke: unexpected error: %v", err)
	}
	if _, err := newLoggedInvitationService(store, l).Create(t.Context(), userAlice, trip); err != nil {
		t.Fatalf("Create invitation: unexpected error: %v", err)
	}
	if err := newLoggedMembershipService(store, l).Remove(t.Context(), userAlice, trip, userDave); err != nil {
		t.Fatalf("Remove: unexpected error: %v", err)
	}
	if err := newLoggedRoomService(store, l).Delete(t.Context(), userAlice, trip); err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}

	checkEntries(t, l,
		wantEntry(userDave, rooms.ActionJoinRoom, trip),
		wantEntry(userBob, rooms.ActionLeaveRoom, trip),
		wantEntry(userAlice, rooms.ActionRenameRoom, trip),
		wantEntry(userAlice, rooms.ActionRevokeInvitation, trip),
		wantEntry(userAlice, rooms.ActionCreateInvitation, trip),
		wantRemoval(userAlice, trip, userDave),
		wantEntry(userAlice, rooms.ActionDeleteRoom, trip),
	)
}

func TestActionLogWritesNothingWhenNothingChanges(t *testing.T) {
	t.Parallel()

	t.Run("a join by a current member changes nothing and logs nothing (REQ-R016, REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		l := &capturingLogger{}

		if _, err := newLoggedJoinService(store, l).Join(t.Context(), userBob, newTestToken(t, 0x44)); err != nil {
			t.Fatalf("Join: unexpected error: %v", err)
		}
		checkEntries(t, l)
	})

	t.Run("a check changes nothing and logs nothing (REQ-R035)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		l := &capturingLogger{}

		if _, err := newLoggedJoinService(store, l).Check(t.Context(), userDave, newTestToken(t, 0x44)); err != nil {
			t.Fatalf("Check: unexpected error: %v", err)
		}
		checkEntries(t, l)
	})

	t.Run("revoking when the room has no active link logs nothing (REQ-R035, REQ-R071)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		l := &capturingLogger{}

		if err := newLoggedInvitationService(store, l).Revoke(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Revoke: unexpected error: %v", err)
		}
		checkEntries(t, l)
	})
}

func TestActionLogWritesNothingForRefusedOrFailedActions(t *testing.T) {
	t.Parallel()

	t.Run("a refused room create (invalid name) logs nothing", func(t *testing.T) {
		t.Parallel()
		l := &capturingLogger{}

		if _, err := newLoggedRoomService(newFakeStore(), l).Create(t.Context(), userAlice, ""); !errors.Is(err, rooms.ErrNameEmpty) {
			t.Fatalf("Create error = %v, want ErrNameEmpty", err)
		}
		checkEntries(t, l)
	})

	t.Run("a room create over the 20-room limit logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, rooms.MaxRoomsPerUser)
		l := &capturingLogger{}

		if _, err := newLoggedRoomService(store, l).Create(t.Context(), userAlice, "Trip"); !errors.Is(err, rooms.ErrRoomLimitReached) {
			t.Fatalf("Create error = %v, want ErrRoomLimitReached", err)
		}
		checkEntries(t, l)
	})

	t.Run("a refused rename by a member logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		l := &capturingLogger{}

		if _, err := newLoggedRoomService(store, l).Rename(t.Context(), userBob, trip, "Trips"); !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Rename error = %v, want ErrNotCreator", err)
		}
		checkEntries(t, l)
	})

	t.Run("a delete that fails in the store logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.fault("EndRoomMemberships", errBoom)
		l := &capturingLogger{}

		if err := newLoggedRoomService(store, l).Delete(t.Context(), userAlice, trip); !errors.Is(err, errBoom) {
			t.Fatalf("Delete error = %v, want the write failure", err)
		}
		checkEntries(t, l)
	})

	t.Run("the creator's leave is refused and logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		l := &capturingLogger{}

		if err := newLoggedMembershipService(store, l).Leave(t.Context(), userAlice, trip); !errors.Is(err, rooms.ErrCreatorCannotLeave) {
			t.Fatalf("Leave error = %v, want ErrCreatorCannotLeave", err)
		}
		checkEntries(t, l)
	})

	t.Run("a removal of the creator is refused and logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		l := &capturingLogger{}

		if err := newLoggedMembershipService(store, l).Remove(t.Context(), userAlice, trip, userAlice); !errors.Is(err, rooms.ErrCannotRemoveCreator) {
			t.Fatalf("Remove error = %v, want ErrCannotRemoveCreator", err)
		}
		checkEntries(t, l)
	})

	t.Run("a create of a link by a member logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		l := &capturingLogger{}

		if _, err := newLoggedInvitationService(store, l).Create(t.Context(), userBob, trip); !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Create error = %v, want ErrNotCreator", err)
		}
		checkEntries(t, l)
	})

	t.Run("a join refused by the room cap logs nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		fillRoom(store, trip, 100, 49)
		store.seedLink(trip, hashOf(t, newTestToken(t, 0x44)), testNow.Add(-time.Hour), false)
		l := &capturingLogger{}

		if _, err := newLoggedJoinService(store, l).Join(t.Context(), userDave, newTestToken(t, 0x44)); !errors.Is(err, rooms.ErrRoomFull) {
			t.Fatalf("Join error = %v, want ErrRoomFull", err)
		}
		checkEntries(t, l)
	})
}

func TestActionLogNeverCarriesTheTokenOrIdentity(t *testing.T) {
	t.Parallel()

	store := newFakeStore()
	trip := store.seedRoom("Trip", userAlice)
	store.seedMember(trip, userBob)
	l := &capturingLogger{}
	// The first token of newLoggedInvitationService is the one for fill 0x11.
	token := newTestToken(t, 0x11)
	hash := hashOf(t, token)

	created, err := newLoggedInvitationService(store, l).Create(t.Context(), userAlice, trip)
	if err != nil {
		t.Fatalf("Create: unexpected error: %v", err)
	}
	if want := testBaseAddress + "#" + token; created.URL != want {
		t.Fatalf("URL = %q, want %q: the test's token is not the created one", created.URL, want)
	}
	if _, err := newLoggedJoinService(store, l).Join(t.Context(), userDave, token); err != nil {
		t.Fatalf("Join: unexpected error: %v", err)
	}
	if err := newLoggedMembershipService(store, l).Remove(t.Context(), userAlice, trip, userBob); err != nil {
		t.Fatalf("Remove: unexpected error: %v", err)
	}
	if len(l.entries) != 3 {
		t.Fatalf("log entries = %d, want 3", len(l.entries))
	}

	dump := fmt.Sprintf("%+v", l.entries)
	secrets := []string{
		token,                        // the invitation token (REQ-R036)
		hex.EncodeToString(hash[:4]), // any part of its digest
		"alice", "bob", "dave",       // logins (REQ-R036)
		"first-", "last-", // names and surnames (REQ-R036)
	}
	for _, s := range secrets {
		if strings.Contains(dump, s) {
			t.Fatalf("a log entry carries %q: %s", s, dump)
		}
	}
}
