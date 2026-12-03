package rooms_test

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// testNow is the application clock of the unit tests (checkpoint 2 ACCEPT-B10).
var testNow = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

// errBoom is the failure a fault injects into the fake store.
var errBoom = errors.New("boom")

// User IDs of the fake store. newFakeStore adds these accounts, all active.
const (
	userAlice int64 = 1
	userBob   int64 = 2
	userCarol int64 = 3
	userDave  int64 = 4
)

// fakeLogins is the login of each account that newFakeStore adds.
var fakeLogins = map[int64]string{
	userAlice: "alice",
	userBob:   "bob",
	userCarol: "carol",
	userDave:  "dave",
}

// fakeClock is the application clock. Tests pass Now to the services.
type fakeClock struct {
	now time.Time
}

// Now returns the time the clock is set to.
func (c *fakeClock) Now() time.Time {
	return c.now
}

type fakeUser struct {
	login   string
	name    string
	surname string
	deleted bool
}

type fakeRoom struct {
	room    rooms.Room
	deleted bool
}

type fakeMembership struct {
	roomID    int64
	userID    int64
	role      rooms.Role
	joinedAt  time.Time
	ended     bool
	endedAt   time.Time
	endReason rooms.EndReason
}

type fakeInvitation struct {
	roomID    int64
	hash      [sha256.Size]byte
	createdAt time.Time
	expiresAt time.Time
	revoked   bool
}

type fakeData struct {
	users       map[int64]fakeUser
	rooms       map[int64]fakeRoom
	memberships []fakeMembership
	invitations []fakeInvitation
	lastRoomID  int64
	// calls records the membership writes in order, so that a test can check which
	// writes a room change makes. A rollback drops them with the data.
	calls []string
}

func (d fakeData) clone() fakeData {
	return fakeData{
		users:       maps.Clone(d.users),
		rooms:       maps.Clone(d.rooms),
		memberships: slices.Clone(d.memberships),
		invitations: slices.Clone(d.invitations),
		lastRoomID:  d.lastRoomID,
		calls:       slices.Clone(d.calls),
	}
}

// roomLive reports whether the room exists and is not deleted (REQ-R051).
func (d fakeData) roomLive(roomID int64) bool {
	r, ok := d.rooms[roomID]
	return ok && !r.deleted
}

// userActive reports whether the account exists and is not soft-deleted (REQ-R074).
func (d fakeData) userActive(userID int64) bool {
	u, ok := d.users[userID]
	return ok && !u.deleted
}

// activeRow returns the index of the active membership of the user in the room, or -1.
func (d fakeData) activeRow(roomID, userID int64) int {
	for i, m := range d.memberships {
		if m.roomID == roomID && m.userID == userID && !m.ended {
			return i
		}
	}
	return -1
}

// endRow ends the membership row at index i.
func (d *fakeData) endRow(i int, at time.Time, reason rooms.EndReason) {
	d.memberships[i].ended = true
	d.memberships[i].endedAt = at
	d.memberships[i].endReason = reason
}

// members returns the active members of a room whose accounts are active (REQ-R074).
func (d fakeData) members(roomID int64) []rooms.MemberView {
	var out []rooms.MemberView
	for _, m := range d.memberships {
		if m.roomID != roomID || m.ended || !d.userActive(m.userID) {
			continue
		}
		u := d.users[m.userID]
		out = append(out, rooms.MemberView{
			UserID:  m.userID,
			Login:   u.login,
			Name:    u.name,
			Surname: u.surname,
			Role:    m.role,
		})
	}
	return out
}

// activeRooms returns the active membership rows of the user in live rooms.
func (d fakeData) activeRooms(userID int64) []fakeMembership {
	var out []fakeMembership
	for _, m := range d.memberships {
		if m.userID == userID && !m.ended && d.roomLive(m.roomID) {
			out = append(out, m)
		}
	}
	return out
}

// fakeStore is an in-memory rooms.Store. It keeps the storage rules the services
// rely on: a deleted room is hidden, an ended membership is not active, a
// soft-deleted account is not a member, a room has one active membership per
// user (REQ-R077), and one creator row (ACCEPT-B9). The PostgreSQL store must
// keep the same rules.
type fakeStore struct {
	data   fakeData
	faults map[string]error
}

func newFakeStore() *fakeStore {
	f := &fakeStore{
		data: fakeData{
			users: map[int64]fakeUser{},
			rooms: map[int64]fakeRoom{},
		},
		faults: map[string]error{},
	}
	for id, login := range fakeLogins {
		f.addUser(id, login)
	}
	return f
}

// InTx runs fn against the data. When fn returns an error, the data is put back
// to the state before fn, so a failed action changes nothing (REQ-R056).
func (f *fakeStore) InTx(_ context.Context, fn func(rooms.Tx) error) error {
	saved := f.data.clone()
	if err := fn(fakeTx{store: f}); err != nil {
		f.data = saved
		return err
	}
	return nil
}

// fault makes the Tx method op return err, to test failures.
func (f *fakeStore) fault(op string, err error) {
	f.faults[op] = err
}

// addUser adds an active account.
func (f *fakeStore) addUser(id int64, login string) {
	f.data.users[id] = fakeUser{login: login, name: "first-" + login, surname: "last-" + login}
}

// softDeleteUser marks the account as soft-deleted (auth REQ-020).
func (f *fakeStore) softDeleteUser(id int64) {
	u := f.data.users[id]
	u.deleted = true
	f.data.users[id] = u
}

// seedRoom adds a live room with its creator's membership row, and returns its ID.
func (f *fakeStore) seedRoom(name string, creatorID int64) int64 {
	f.data.lastRoomID++
	id := f.data.lastRoomID
	f.data.rooms[id] = fakeRoom{room: rooms.Room{ID: id, Name: name, CreatorUserID: creatorID, CreatedAt: testNow}}
	f.data.memberships = append(f.data.memberships, fakeMembership{
		roomID: id, userID: creatorID, role: rooms.RoleCreator, joinedAt: testNow,
	})
	return id
}

// seedMember adds an active member row to a room.
func (f *fakeStore) seedMember(roomID, userID int64) {
	f.data.memberships = append(f.data.memberships, fakeMembership{
		roomID: roomID, userID: userID, role: rooms.RoleMember, joinedAt: testNow,
	})
}

// seedLeft adds a membership that has already ended by a leave.
func (f *fakeStore) seedLeft(roomID, userID int64) {
	f.seedMember(roomID, userID)
	i := f.data.activeRow(roomID, userID)
	f.data.endRow(i, testNow, rooms.EndLeft)
}

// seedRemoved adds a membership that the creator ended by a removal at the given time (REQ-R031).
func (f *fakeStore) seedRemoved(roomID, userID int64, at time.Time) {
	f.seedMember(roomID, userID)
	i := f.data.activeRow(roomID, userID)
	f.data.endRow(i, at, rooms.EndRemoved)
}

// addUsers adds n active accounts, with IDs from firstID on, so that a room can be filled to its cap.
func (f *fakeStore) addUsers(firstID int64, n int) {
	for i := range int64(n) {
		f.addUser(firstID+i, "user"+fmt.Sprint(firstID+i))
	}
}

// seedInvitation adds an invitation link of a room.
func (f *fakeStore) seedInvitation(roomID int64, expiresAt time.Time, revoked bool) {
	f.data.invitations = append(f.data.invitations, fakeInvitation{roomID: roomID, expiresAt: expiresAt, revoked: revoked})
}

// seedLink adds an invitation link with the given token digest, created at createdAt
// and expiring 7 days later (REQ-R011).
func (f *fakeStore) seedLink(roomID int64, hash [sha256.Size]byte, createdAt time.Time, revoked bool) {
	f.data.invitations = append(f.data.invitations, fakeInvitation{
		roomID: roomID, hash: hash, createdAt: createdAt, expiresAt: rooms.ExpiresAt(createdAt), revoked: revoked,
	})
}

// unrevokedLink returns the room's link that has no revoked time, if there is one.
func (f *fakeStore) unrevokedLink(roomID int64) (fakeInvitation, bool) {
	for _, inv := range f.data.invitations {
		if inv.roomID == roomID && !inv.revoked {
			return inv, true
		}
	}
	return fakeInvitation{}, false
}

// unrevokedLinks returns the number of the room's links that have no revoked time.
func (f *fakeStore) unrevokedLinks(roomID int64) int {
	n := 0
	for _, inv := range f.data.invitations {
		if inv.roomID == roomID && !inv.revoked {
			n++
		}
	}
	return n
}

// markDeleted deletes a room the way REQ-R051 says: hidden, links revoked, memberships ended.
func (f *fakeStore) markDeleted(roomID int64) {
	r := f.data.rooms[roomID]
	r.deleted = true
	f.data.rooms[roomID] = r
	for i := range f.data.memberships {
		if f.data.memberships[i].roomID == roomID && !f.data.memberships[i].ended {
			f.data.endRow(i, testNow, rooms.EndRoomDeleted)
		}
	}
	for i := range f.data.invitations {
		if f.data.invitations[i].roomID == roomID {
			f.data.invitations[i].revoked = true
		}
	}
}

// snapshot returns a copy of the stored data, to compare before and after an action.
func (f *fakeStore) snapshot() fakeData {
	return f.data.clone()
}

// roomKept reports whether the room row exists, deleted or not (REQ-R070).
func (f *fakeStore) roomKept(roomID int64) bool {
	_, ok := f.data.rooms[roomID]
	return ok
}

// roomName returns the stored name of a room row.
func (f *fakeStore) roomName(roomID int64) string {
	return f.data.rooms[roomID].room.Name
}

// roomDeleted reports whether the room is deleted.
func (f *fakeStore) roomDeleted(roomID int64) bool {
	return f.data.rooms[roomID].deleted
}

// roomCount returns the number of room rows, deleted or not.
func (f *fakeStore) roomCount() int {
	return len(f.data.rooms)
}

// room returns the stored room row.
func (f *fakeStore) room(roomID int64) (rooms.Room, bool) {
	r, ok := f.data.rooms[roomID]
	return r.room, ok
}

// latestRow returns the last membership row of the user in the room.
func (f *fakeStore) latestRow(roomID, userID int64) (fakeMembership, bool) {
	for i := len(f.data.memberships) - 1; i >= 0; i-- {
		m := f.data.memberships[i]
		if m.roomID == roomID && m.userID == userID {
			return m, true
		}
	}
	return fakeMembership{}, false
}

// activeRole returns the role of the user's active membership of the room.
func (f *fakeStore) activeRole(roomID, userID int64) (rooms.Role, bool) {
	i := f.data.activeRow(roomID, userID)
	if i < 0 {
		return "", false
	}
	return f.data.memberships[i].role, true
}

// invitationRevoked reports whether every link of the room is revoked.
func (f *fakeStore) invitationRevoked(roomID int64) bool {
	for _, inv := range f.data.invitations {
		if inv.roomID == roomID && !inv.revoked {
			return false
		}
	}
	return true
}

// userView is the member view of a fake account, for expected values in tests.
func userView(id int64, role rooms.Role) rooms.MemberView {
	login := fakeLogins[id]
	return rooms.MemberView{
		UserID:  id,
		Login:   login,
		Name:    "first-" + login,
		Surname: "last-" + login,
		Role:    role,
	}
}

// fakeTx is the transaction of fakeStore. It is valid only inside InTx.
type fakeTx struct {
	store *fakeStore
}

// fault returns the error set for op, if any.
func (t fakeTx) fault(op string) error {
	return t.store.faults[op]
}

func (t fakeTx) RoomByID(_ context.Context, roomID int64) (rooms.Room, error) {
	if err := t.fault("RoomByID"); err != nil {
		return rooms.Room{}, err
	}
	if !t.store.data.roomLive(roomID) {
		return rooms.Room{}, rooms.ErrNotFound
	}
	return t.store.data.rooms[roomID].room, nil
}

func (t fakeTx) ActiveMembership(_ context.Context, roomID, userID int64) (rooms.Membership, error) {
	if err := t.fault("ActiveMembership"); err != nil {
		return rooms.Membership{}, err
	}
	d := t.store.data
	i := d.activeRow(roomID, userID)
	if i < 0 || !d.roomLive(roomID) || !d.userActive(userID) {
		return rooms.Membership{}, rooms.ErrNotFound
	}
	m := d.memberships[i]
	return rooms.Membership{RoomID: m.roomID, UserID: m.userID, Role: m.role, JoinedAt: m.joinedAt}, nil
}

func (t fakeTx) ActiveMembers(_ context.Context, roomID int64) ([]rooms.MemberView, error) {
	if err := t.fault("ActiveMembers"); err != nil {
		return nil, err
	}
	return t.store.data.members(roomID), nil
}

func (t fakeTx) CountActiveMembers(_ context.Context, roomID int64) (int, error) {
	if err := t.fault("CountActiveMembers"); err != nil {
		return 0, err
	}
	return len(t.store.data.members(roomID)), nil
}

func (t fakeTx) CountActiveRooms(_ context.Context, userID int64) (int, error) {
	if err := t.fault("CountActiveRooms"); err != nil {
		return 0, err
	}
	return len(t.store.data.activeRooms(userID)), nil
}

func (t fakeTx) ListRooms(_ context.Context, userID int64) ([]rooms.RoomSummary, error) {
	if err := t.fault("ListRooms"); err != nil {
		return nil, err
	}
	d := t.store.data
	var out []rooms.RoomSummary
	for _, m := range d.activeRooms(userID) {
		r := d.rooms[m.roomID].room
		out = append(out, rooms.RoomSummary{
			ID:          r.ID,
			Name:        r.Name,
			Role:        m.role,
			MemberCount: len(d.members(r.ID)),
		})
	}
	// The fake sorts by ID only. The spec's order (REQ-R061) is the store's
	// ORDER BY with the database collation, which a fake cannot check.
	slices.SortFunc(out, func(a, b rooms.RoomSummary) int { return cmp.Compare(a.ID, b.ID) })
	return out, nil
}

func (t fakeTx) ActiveInvitationExpiry(_ context.Context, roomID int64, now time.Time) (time.Time, error) {
	if err := t.fault("ActiveInvitationExpiry"); err != nil {
		return time.Time{}, err
	}
	d := t.store.data
	if !d.roomLive(roomID) {
		return time.Time{}, rooms.ErrNotFound
	}
	for _, inv := range d.invitations {
		if inv.roomID == roomID && !inv.revoked && inv.expiresAt.After(now) {
			return inv.expiresAt, nil
		}
	}
	return time.Time{}, rooms.ErrNotFound
}

func (t fakeTx) InsertRoom(_ context.Context, in rooms.NewRoom) (rooms.Room, error) {
	if err := t.fault("InsertRoom"); err != nil {
		return rooms.Room{}, err
	}
	d := &t.store.data
	d.lastRoomID++
	room := rooms.Room{ID: d.lastRoomID, Name: in.Name, CreatorUserID: in.CreatorUserID, CreatedAt: in.CreatedAt}
	d.rooms[room.ID] = fakeRoom{room: room}
	return room, nil
}

func (t fakeTx) InsertMembership(_ context.Context, m rooms.Membership) error {
	if err := t.fault("InsertMembership"); err != nil {
		return err
	}
	d := &t.store.data
	if d.activeRow(m.RoomID, m.UserID) >= 0 {
		return rooms.ErrAlreadyActiveMember
	}
	if m.Role == rooms.RoleCreator {
		for _, row := range d.memberships {
			if row.roomID == m.RoomID && row.role == rooms.RoleCreator {
				return errors.New("fake: room already has a creator row (ACCEPT-B9)")
			}
		}
	}
	d.memberships = append(d.memberships, fakeMembership{
		roomID: m.RoomID, userID: m.UserID, role: m.Role, joinedAt: m.JoinedAt,
	})
	return nil
}

func (t fakeTx) RenameRoom(_ context.Context, roomID int64, name string) error {
	if err := t.fault("RenameRoom"); err != nil {
		return err
	}
	if !t.store.data.roomLive(roomID) {
		return rooms.ErrNotFound
	}
	r := t.store.data.rooms[roomID]
	r.room.Name = name
	t.store.data.rooms[roomID] = r
	return nil
}

func (t fakeTx) SetRoomDeleted(_ context.Context, roomID int64, _ time.Time) error {
	if err := t.fault("SetRoomDeleted"); err != nil {
		return err
	}
	if !t.store.data.roomLive(roomID) {
		return rooms.ErrNotFound
	}
	r := t.store.data.rooms[roomID]
	r.deleted = true
	t.store.data.rooms[roomID] = r
	return nil
}

func (t fakeTx) RevokeInvitations(_ context.Context, roomID int64, _ time.Time) error {
	if err := t.fault("RevokeInvitations"); err != nil {
		return err
	}
	for i := range t.store.data.invitations {
		if t.store.data.invitations[i].roomID == roomID {
			t.store.data.invitations[i].revoked = true
		}
	}
	return nil
}

func (t fakeTx) EndMembership(_ context.Context, roomID, userID int64, at time.Time, reason rooms.EndReason) error {
	if err := t.fault("EndMembership"); err != nil {
		return err
	}
	d := &t.store.data
	i := d.activeRow(roomID, userID)
	if i < 0 {
		return rooms.ErrNotFound
	}
	d.endRow(i, at, reason)
	d.calls = append(d.calls, fmt.Sprintf("membership room=%d user=%d reason=%s", roomID, userID, reason))
	return nil
}

func (t fakeTx) EndRoomMemberships(_ context.Context, roomID int64, at time.Time, reason rooms.EndReason) error {
	if err := t.fault("EndRoomMemberships"); err != nil {
		return err
	}
	d := &t.store.data
	for i := range d.memberships {
		if d.memberships[i].roomID == roomID && !d.memberships[i].ended {
			d.endRow(i, at, reason)
		}
	}
	d.calls = append(d.calls, fmt.Sprintf("room-memberships room=%d reason=%s", roomID, reason))
	return nil
}

// callLog returns the membership writes made so far, in order. A room change writes no event
// row (REQ-E028 to REQ-E030), so no event write is ever recorded.
func (f *fakeStore) callLog() []string {
	return slices.Clone(f.data.calls)
}

func (t fakeTx) InsertInvitation(_ context.Context, inv rooms.Invitation) error {
	if err := t.fault("InsertInvitation"); err != nil {
		return err
	}
	d := &t.store.data
	for _, row := range d.invitations {
		if row.hash == inv.TokenHash {
			return errors.New("fake: token hash already stored (room_invitations_token_hash_key)")
		}
		if row.roomID == inv.RoomID && !row.revoked && !inv.Revoked {
			return errors.New("fake: room already has an unrevoked link (room_invitations_one_unrevoked_key)")
		}
	}
	d.invitations = append(d.invitations, fakeInvitation{
		roomID: inv.RoomID, hash: inv.TokenHash, createdAt: inv.CreatedAt, expiresAt: inv.ExpiresAt, revoked: inv.Revoked,
	})
	return nil
}

func (t fakeTx) InvitationByHash(_ context.Context, hash [sha256.Size]byte) (rooms.Invitation, error) {
	if err := t.fault("InvitationByHash"); err != nil {
		return rooms.Invitation{}, err
	}
	for _, row := range t.store.data.invitations {
		if row.hash == hash {
			return rooms.Invitation{
				RoomID:    row.roomID,
				TokenHash: row.hash,
				CreatedAt: row.createdAt,
				ExpiresAt: row.expiresAt,
				Revoked:   row.revoked,
			}, nil
		}
	}
	return rooms.Invitation{}, rooms.ErrNotFound
}

func (t fakeTx) RemovalTime(_ context.Context, roomID, userID int64) (time.Time, error) {
	if err := t.fault("RemovalTime"); err != nil {
		return time.Time{}, err
	}
	var latest time.Time
	found := false
	for _, m := range t.store.data.memberships {
		if m.roomID != roomID || m.userID != userID || !m.ended || m.endReason != rooms.EndRemoved {
			continue
		}
		if !found || m.endedAt.After(latest) {
			latest = m.endedAt
		}
		found = true
	}
	if !found {
		return time.Time{}, rooms.ErrNotFound
	}
	return latest, nil
}
