package rooms_test

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// newRoomService returns a RoomService on store with the application clock at testNow.
func newRoomService(store *fakeStore) *rooms.RoomService {
	clock := &fakeClock{now: testNow}
	return rooms.NewRoomService(store, clock.Now)
}

// seedRooms adds n live rooms created by creatorID, and returns their IDs.
func seedRooms(store *fakeStore, creatorID int64, n int) []int64 {
	ids := make([]int64, 0, n)
	for i := range n {
		ids = append(ids, store.seedRoom(fmt.Sprintf("Room %d", i), creatorID))
	}
	return ids
}

// sortSummaries orders room summaries by ID, so that tests do not depend on the order of the store.
func sortSummaries(s []rooms.RoomSummary) []rooms.RoomSummary {
	out := slices.Clone(s)
	slices.SortFunc(out, func(a, b rooms.RoomSummary) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// sortMembers orders member views by user ID, so that tests do not depend on the order of the store.
func sortMembers(m []rooms.MemberView) []rooms.MemberView {
	out := slices.Clone(m)
	slices.SortFunc(out, func(a, b rooms.MemberView) int { return cmp.Compare(a.UserID, b.UserID) })
	return out
}

func TestRoomServiceCreate(t *testing.T) {
	t.Parallel()

	t.Run("stores the room with the creator as its only member", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()

		got, err := newRoomService(store).Create(t.Context(), userAlice, "Trip")
		if err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		if got.ID == 0 {
			t.Fatal("Create returned no room ID")
		}
		want := rooms.RoomSummary{ID: got.ID, Name: "Trip", Role: rooms.RoleCreator, MemberCount: 1}
		if got != want {
			t.Fatalf("Create = %+v, want %+v", got, want)
		}
		room, ok := store.room(got.ID)
		if !ok {
			t.Fatal("the room is not stored")
		}
		if room.CreatorUserID != userAlice || !room.CreatedAt.Equal(testNow) {
			t.Fatalf("stored room = %+v, want creator %d and created at the clock time", room, userAlice)
		}
		role, ok := store.activeRole(got.ID, userAlice)
		if !ok || role != rooms.RoleCreator {
			t.Fatalf("creator membership: active=%v role=%q, want an active creator row", ok, role)
		}
		if m, _ := store.latestRow(got.ID, userAlice); !m.joinedAt.Equal(testNow) {
			t.Fatalf("creator membership joined at %v, want the clock time %v", m.joinedAt, testNow)
		}
	})

	t.Run("stores the normalised name (REQ-R020, REQ-R021, REQ-R075)", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name string
			in   string
			want string
		}{
			{name: "surrounding spaces are removed", in: "  Trip  ", want: "Trip"},
			{name: "repeated inner spaces collapse to one", in: "Trip   to  Rome", want: "Trip to Rome"},
			{name: "letter and combining accent become one character", in: "Café", want: "Café"},
			{name: "typographic apostrophe is stored as U+0027", in: "Ann’s trip", want: "Ann's trip"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				store := newFakeStore()

				got, err := newRoomService(store).Create(t.Context(), userAlice, tt.in)
				if err != nil {
					t.Fatalf("Create(%q): unexpected error: %v", tt.in, err)
				}
				if got.Name != tt.want {
					t.Fatalf("Create(%q).Name = %q, want %q", tt.in, got.Name, tt.want)
				}
				if name := store.roomName(got.ID); name != tt.want {
					t.Fatalf("stored name = %q, want %q", name, tt.want)
				}
			})
		}
	})

	t.Run("refuses an invalid name and stores no room (REQ-R020 to REQ-R023)", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			in      string
			wantErr error
		}{
			{name: "empty", in: "", wantErr: rooms.ErrNameEmpty},
			{name: "only spaces", in: "   ", wantErr: rooms.ErrNameEmpty},
			{name: "fifty-one characters", in: strings.Repeat("a", 51), wantErr: rooms.ErrNameTooLong},
			{name: "tab inside", in: "Trip\tRome", wantErr: rooms.ErrNameCharacters},
			{name: "no-break space inside", in: "Trip Rome", wantErr: rooms.ErrNameCharacters},
			{name: "character outside the allowed set", in: "Trip#1", wantErr: rooms.ErrNameCharacters},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				store := newFakeStore()

				_, err := newRoomService(store).Create(t.Context(), userAlice, tt.in)
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Create(%q) error = %v, want %v", tt.in, err, tt.wantErr)
				}
				if store.roomCount() != 0 {
					t.Fatalf("a refused name stored %d room rows, want none", store.roomCount())
				}
			})
		}
	})

	t.Run("the 20th room is allowed (REQ-R026)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, 19)

		if _, err := newRoomService(store).Create(t.Context(), userAlice, "Twentieth"); err != nil {
			t.Fatalf("Create with 19 rooms: unexpected error: %v", err)
		}
	})

	t.Run("the 21st room is refused with room_limit_reached and stores nothing (REQ-R026)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, 20)
		before := store.roomCount()

		_, err := newRoomService(store).Create(t.Context(), userAlice, "Twenty-one")
		if !errors.Is(err, rooms.ErrRoomLimitReached) {
			t.Fatalf("Create with 20 rooms error = %v, want ErrRoomLimitReached", err)
		}
		if store.roomCount() != before {
			t.Fatalf("room rows = %d, want %d (no new room)", store.roomCount(), before)
		}
	})

	t.Run("rooms of other users do not count toward the cap", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userBob, 20)

		if _, err := newRoomService(store).Create(t.Context(), userAlice, "Trip"); err != nil {
			t.Fatalf("Create while another user has 20 rooms: unexpected error: %v", err)
		}
	})

	t.Run("rooms the user left do not count toward the cap", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		ids := seedRooms(store, userBob, 20)
		for i, id := range ids {
			if i == 0 {
				store.seedLeft(id, userAlice)
				continue
			}
			store.seedMember(id, userAlice)
		}

		if _, err := newRoomService(store).Create(t.Context(), userAlice, "Trip"); err != nil {
			t.Fatalf("Create with 19 active rooms and one left: unexpected error: %v", err)
		}
	})

	t.Run("rooms that are deleted do not count toward the cap", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		ids := seedRooms(store, userAlice, 20)
		store.markDeleted(ids[0])

		if _, err := newRoomService(store).Create(t.Context(), userAlice, "Trip"); err != nil {
			t.Fatalf("Create with 19 live rooms and one deleted: unexpected error: %v", err)
		}
	})

	t.Run("the name is checked before the room limit (REQ-R033 step 5 before step 6)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		seedRooms(store, userAlice, 20)

		_, err := newRoomService(store).Create(t.Context(), userAlice, "")
		if !errors.Is(err, rooms.ErrNameEmpty) {
			t.Fatalf("Create with an empty name at the cap: error = %v, want ErrNameEmpty", err)
		}
	})

	t.Run("a failed membership insert leaves no room behind (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.fault("InsertMembership", errBoom)

		_, err := newRoomService(store).Create(t.Context(), userAlice, "Trip")
		if !errors.Is(err, errBoom) {
			t.Fatalf("Create error = %v, want the store error", err)
		}
		if store.roomCount() != 0 {
			t.Fatalf("room rows = %d after a failed create, want none", store.roomCount())
		}
	})
}

func TestRoomServiceList(t *testing.T) {
	t.Parallel()

	t.Run("returns no rooms when the user is in none", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()

		got, err := newRoomService(store).List(t.Context(), userAlice)
		if err != nil {
			t.Fatalf("List: unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("List = %+v, want no rooms", got)
		}
	})

	t.Run("returns the user's rooms with the role and the member count (REQ-R003, REQ-R061)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		rome := store.seedRoom("Rome", userBob)
		store.seedMember(rome, userAlice)

		got, err := newRoomService(store).List(t.Context(), userAlice)
		if err != nil {
			t.Fatalf("List: unexpected error: %v", err)
		}
		want := []rooms.RoomSummary{
			{ID: trip, Name: "Trip", Role: rooms.RoleCreator, MemberCount: 2},
			{ID: rome, Name: "Rome", Role: rooms.RoleMember, MemberCount: 2},
		}
		if !reflect.DeepEqual(sortSummaries(got), want) {
			t.Fatalf("List = %+v, want %+v", got, want)
		}
	})

	t.Run("leaves out rooms the user left, rooms deleted and rooms of other users (REQ-R009)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		left := store.seedRoom("Left", userBob)
		store.seedLeft(left, userAlice)
		deleted := store.seedRoom("Deleted", userAlice)
		store.markDeleted(deleted)
		store.seedRoom("Other", userBob)

		got, err := newRoomService(store).List(t.Context(), userAlice)
		if err != nil {
			t.Fatalf("List: unexpected error: %v", err)
		}
		want := []rooms.RoomSummary{{ID: trip, Name: "Trip", Role: rooms.RoleCreator, MemberCount: 1}}
		if !reflect.DeepEqual(sortSummaries(got), want) {
			t.Fatalf("List = %+v, want %+v", got, want)
		}
	})

	t.Run("counts only active members in the member count (REQ-R074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedMember(trip, userCarol)
		store.softDeleteUser(userCarol)

		got, err := newRoomService(store).List(t.Context(), userAlice)
		if err != nil {
			t.Fatalf("List: unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].MemberCount != 2 {
			t.Fatalf("List = %+v, want one room with member count 2", got)
		}
	})

	t.Run("returns the error of the store", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.fault("ListRooms", errBoom)

		_, err := newRoomService(store).List(t.Context(), userAlice)
		if !errors.Is(err, errBoom) {
			t.Fatalf("List error = %v, want the store error", err)
		}
	})
}

func TestRoomServicePage(t *testing.T) {
	t.Parallel()

	expires := testNow.Add(7 * 24 * time.Hour)

	t.Run("a member sees the room and the members, with no invitation field (ACCEPT-F6)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedInvitation(trip, expires, false)

		got, err := newRoomService(store).Page(t.Context(), userBob, trip)
		if err != nil {
			t.Fatalf("Page: unexpected error: %v", err)
		}
		if got.ID != trip || got.Name != "Trip" || got.Role != rooms.RoleMember {
			t.Fatalf("Page = %+v, want room %d named Trip, role member", got, trip)
		}
		if got.Invitation != nil {
			t.Fatalf("Page.Invitation = %+v for a member, want nil (absent)", *got.Invitation)
		}
		want := []rooms.MemberView{userView(userAlice, rooms.RoleCreator), userView(userBob, rooms.RoleMember)}
		if !reflect.DeepEqual(sortMembers(got.Members), want) {
			t.Fatalf("Page.Members = %+v, want %+v", got.Members, want)
		}
	})

	t.Run("the creator sees an active invitation with its expiry time", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedInvitation(trip, expires, false)

		got, err := newRoomService(store).Page(t.Context(), userAlice, trip)
		if err != nil {
			t.Fatalf("Page: unexpected error: %v", err)
		}
		if got.Invitation == nil || !got.Invitation.Active || got.Invitation.ExpiresAt == nil {
			t.Fatalf("Page.Invitation = %+v, want active with an expiry", got.Invitation)
		}
		if !got.Invitation.ExpiresAt.Equal(expires) {
			t.Fatalf("Page.Invitation.ExpiresAt = %v, want %v", *got.Invitation.ExpiresAt, expires)
		}
	})

	t.Run("the creator sees no active invitation when there is none (REQ-R013)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		got, err := newRoomService(store).Page(t.Context(), userAlice, trip)
		if err != nil {
			t.Fatalf("Page: unexpected error: %v", err)
		}
		want := &rooms.InvitationStatus{Active: false, ExpiresAt: nil}
		if !reflect.DeepEqual(got.Invitation, want) {
			t.Fatalf("Page.Invitation = %+v, want %+v", got.Invitation, want)
		}
	})

	t.Run("an expired or revoked link is not active", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name      string
			expiresAt time.Time
			revoked   bool
		}{
			{name: "expired", expiresAt: testNow.Add(-time.Second), revoked: false},
			{name: "revoked", expiresAt: expires, revoked: true},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				store := newFakeStore()
				trip := store.seedRoom("Trip", userAlice)
				store.seedInvitation(trip, tt.expiresAt, tt.revoked)

				got, err := newRoomService(store).Page(t.Context(), userAlice, trip)
				if err != nil {
					t.Fatalf("Page: unexpected error: %v", err)
				}
				if got.Invitation == nil || got.Invitation.Active {
					t.Fatalf("Page.Invitation = %+v, want inactive", got.Invitation)
				}
			})
		}
	})

	t.Run("a soft-deleted member and a member who left are not listed (REQ-R074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedMember(trip, userCarol)
		store.softDeleteUser(userBob)
		store.seedLeft(trip, userDave)

		got, err := newRoomService(store).Page(t.Context(), userAlice, trip)
		if err != nil {
			t.Fatalf("Page: unexpected error: %v", err)
		}
		want := []rooms.MemberView{userView(userAlice, rooms.RoleCreator), userView(userCarol, rooms.RoleMember)}
		if !reflect.DeepEqual(sortMembers(got.Members), want) {
			t.Fatalf("Page.Members = %+v, want %+v", got.Members, want)
		}
	})

	t.Run("a non-member gets not_found and no members (REQ-R048)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		got, err := newRoomService(store).Page(t.Context(), userDave, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Page error = %v, want ErrNotFound", err)
		}
		if got.Members != nil {
			t.Fatalf("Page.Members = %+v for a non-member, want none", got.Members)
		}
	})

	t.Run("a deleted room and an unknown room get not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.markDeleted(trip)
		svc := newRoomService(store)

		if _, err := svc.Page(t.Context(), userAlice, trip); !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Page of a deleted room error = %v, want ErrNotFound", err)
		}
		if _, err := svc.Page(t.Context(), userAlice, 999); !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Page of an unknown room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("returns the error of the store", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.fault("RoomByID", errBoom)

		_, err := newRoomService(store).Page(t.Context(), userAlice, trip)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Page error = %v, want the store error", err)
		}
	})
}

func TestRoomServiceRename(t *testing.T) {
	t.Parallel()

	t.Run("the creator renames the room and gets the updated summary (REQ-R029)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		got, err := newRoomService(store).Rename(t.Context(), userAlice, trip, "  Rome  ")
		if err != nil {
			t.Fatalf("Rename: unexpected error: %v", err)
		}
		want := rooms.RoomSummary{ID: trip, Name: "Rome", Role: rooms.RoleCreator, MemberCount: 2}
		if got != want {
			t.Fatalf("Rename = %+v, want %+v", got, want)
		}
		if name := store.roomName(trip); name != "Rome" {
			t.Fatalf("stored name = %q, want %q", name, "Rome")
		}
	})

	t.Run("a member who is not the creator gets not_creator and the name stays (REQ-R029)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		_, err := newRoomService(store).Rename(t.Context(), userBob, trip, "Rome")
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Rename by a member error = %v, want ErrNotCreator", err)
		}
		if name := store.roomName(trip); name != "Trip" {
			t.Fatalf("stored name = %q, want it unchanged", name)
		}
	})

	t.Run("a member with an empty name gets not_creator, not a validation error (REQ-R033 step 4 before step 5)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		_, err := newRoomService(store).Rename(t.Context(), userBob, trip, "")
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Rename by a member with an empty name error = %v, want ErrNotCreator", err)
		}
	})

	t.Run("a non-member gets not_found even with an empty name (REQ-R033 step 3 first)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		_, err := newRoomService(store).Rename(t.Context(), userDave, trip, "")
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Rename by a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("the creator with an invalid name gets the name error and the name stays (REQ-R020 to REQ-R023)", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name    string
			in      string
			wantErr error
		}{
			{name: "empty", in: "", wantErr: rooms.ErrNameEmpty},
			{name: "tab", in: "Ro\tme", wantErr: rooms.ErrNameCharacters},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				store := newFakeStore()
				trip := store.seedRoom("Trip", userAlice)

				_, err := newRoomService(store).Rename(t.Context(), userAlice, trip, tt.in)
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Rename error = %v, want %v", err, tt.wantErr)
				}
				if name := store.roomName(trip); name != "Trip" {
					t.Fatalf("stored name = %q, want it unchanged", name)
				}
			})
		}
	})

	t.Run("a deleted room gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.markDeleted(trip)

		_, err := newRoomService(store).Rename(t.Context(), userAlice, trip, "Rome")
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Rename of a deleted room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed write leaves the name unchanged (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.fault("RenameRoom", errBoom)

		_, err := newRoomService(store).Rename(t.Context(), userAlice, trip, "Rome")
		if !errors.Is(err, errBoom) {
			t.Fatalf("Rename error = %v, want the store error", err)
		}
		if name := store.roomName(trip); name != "Trip" {
			t.Fatalf("stored name = %q, want it unchanged", name)
		}
	})
}

func TestRoomServiceDelete(t *testing.T) {
	t.Parallel()

	t.Run("the creator deletes the room: hidden, links revoked, memberships ended as room_deleted (REQ-R051)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedInvitation(trip, testNow.Add(time.Hour), false)
		svc := newRoomService(store)

		if err := svc.Delete(t.Context(), userAlice, trip); err != nil {
			t.Fatalf("Delete: unexpected error: %v", err)
		}
		if !store.roomDeleted(trip) {
			t.Fatal("the room is not marked deleted")
		}
		if !store.roomKept(trip) {
			t.Fatal("the room row was removed, want it kept (REQ-R070)")
		}
		if !store.invitationRevoked(trip) {
			t.Fatal("an invitation link is still active after the delete")
		}
		for _, id := range []int64{userAlice, userBob} {
			m, ok := store.latestRow(trip, id)
			if !ok || !m.ended || m.endReason != rooms.EndRoomDeleted {
				t.Fatalf("membership of user %d = %+v, want ended as room_deleted", id, m)
			}
		}
		if got, err := svc.List(t.Context(), userBob); err != nil || len(got) != 0 {
			t.Fatalf("List of a member after the delete = %+v, %v, want no rooms", got, err)
		}
		if _, err := svc.Page(t.Context(), userAlice, trip); !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Page after the delete error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a member who is not the creator gets not_creator and the room stays (REQ-R030)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)

		err := newRoomService(store).Delete(t.Context(), userBob, trip)
		if !errors.Is(err, rooms.ErrNotCreator) {
			t.Fatalf("Delete by a member error = %v, want ErrNotCreator", err)
		}
		if store.roomDeleted(trip) {
			t.Fatal("the room was deleted by a member")
		}
	})

	t.Run("a non-member gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)

		err := newRoomService(store).Delete(t.Context(), userDave, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Delete by a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a room that is already deleted gets not_found", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.markDeleted(trip)

		err := newRoomService(store).Delete(t.Context(), userAlice, trip)
		if !errors.Is(err, rooms.ErrNotFound) {
			t.Fatalf("Delete of a deleted room error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed step rolls back every change (REQ-R056)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		trip := store.seedRoom("Trip", userAlice)
		store.seedMember(trip, userBob)
		store.seedInvitation(trip, testNow.Add(time.Hour), false)
		store.fault("EndRoomMemberships", errBoom)
		before := store.snapshot()

		err := newRoomService(store).Delete(t.Context(), userAlice, trip)
		if !errors.Is(err, errBoom) {
			t.Fatalf("Delete error = %v, want the store error", err)
		}
		if !reflect.DeepEqual(store.snapshot(), before) {
			t.Fatal("a failed delete changed the stored data")
		}
	})
}
