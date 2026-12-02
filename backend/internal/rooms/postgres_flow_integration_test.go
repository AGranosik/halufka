//go:build integration

package rooms_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// testBase is the base address of the invitation links in these tests (REQ-R019).
const testBase = "https://localhost:3443"

// testClock is the application clock of one test. Only the test goroutine moves it,
// and goroutines only read it.
type testClock struct {
	now time.Time
}

// Now returns the time of the clock.
func (c *testClock) Now() time.Time {
	return c.now
}

// advance moves the clock forward by d.
func (c *testClock) advance(d time.Duration) {
	c.now = c.now.Add(d)
}

// flow is the set of room services of one test, over one store.
type flow struct {
	clock   *testClock
	rooms   *rooms.RoomService
	members *rooms.MembershipService
	invites *rooms.InvitationService
	joins   *rooms.JoinService
}

// newFlow returns the services over store, with the clock at storeTime.
func newFlow(store rooms.Store) *flow {
	clock := &testClock{now: storeTime}
	return &flow{
		clock:   clock,
		rooms:   rooms.NewRoomService(store, clock.Now),
		members: rooms.NewMembershipService(store, clock.Now),
		invites: rooms.NewInvitationService(store, clock.Now, rand.Reader, testBase),
		joins:   rooms.NewJoinService(store, clock.Now),
	}
}

// createRoom creates a room for the user and fails the test on error.
func (f *flow) createRoom(ctx context.Context, t *testing.T, user int64, name string) rooms.RoomSummary {
	t.Helper()
	room, err := f.rooms.Create(ctx, user, name)
	if err != nil {
		t.Fatalf("Create(%q): %v", name, err)
	}
	return room
}

// createLink makes the room's new link as its creator and returns the token, which is
// the part of the URL after '#' (REQ-R050).
func (f *flow) createLink(ctx context.Context, t *testing.T, creator, roomID int64) string {
	t.Helper()
	inv, err := f.invites.Create(ctx, creator, roomID)
	if err != nil {
		t.Fatalf("invitation Create: %v", err)
	}
	token, ok := strings.CutPrefix(inv.URL, testBase+"#")
	if !ok {
		t.Fatalf("URL %q does not start with the base address and '#'", inv.URL)
	}
	return token
}

// join runs the join route for the user and fails the test on error.
func (f *flow) join(ctx context.Context, t *testing.T, user int64, token string) rooms.JoinResult {
	t.Helper()
	res, err := f.joins.Join(ctx, user, token)
	if err != nil {
		t.Fatalf("Join(user %d): %v", user, err)
	}
	return res
}

// runConcurrently runs fn(0) to fn(n-1) in n goroutines that start together, and
// returns when all of them have finished. Each call writes only its own index.
func runConcurrently(n int, fn func(i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			fn(i)
		}()
	}
	close(start)
	wg.Wait()
}

// TestRejoinAfterLeaveAddsRowAndKeepsHistory covers REQ-R016, REQ-R027, REQ-R069 and
// REQ-R077: a join by a current member changes nothing, and a rejoin after a leave adds
// a new row while the earlier row stays as history.
func TestRejoinAfterLeaveAddsRowAndKeepsHistory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	creator, joiner := ids[0], ids[1]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Trip")
	token := f.createLink(ctx, t, creator, room.ID)

	if res := f.join(ctx, t, joiner, token); !res.Joined {
		t.Fatalf("first join: Joined = false, want true")
	}
	if res := f.join(ctx, t, joiner, token); res.Joined {
		t.Fatalf("join by a current member: Joined = true, want false (REQ-R016)")
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE user_id = $1`, joiner); got != 1 {
		t.Fatalf("rows after a join by a current member = %d, want 1", got)
	}

	f.clock.advance(time.Minute)
	if err := f.members.Leave(ctx, joiner, room.ID); err != nil {
		t.Fatalf("Leave: %v", err)
	}
	f.clock.advance(time.Minute)
	if res := f.join(ctx, t, joiner, token); !res.Joined {
		t.Fatalf("rejoin with the same link: Joined = false, want true (REQ-R077)")
	}

	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE user_id = $1`, joiner); got != 2 {
		t.Fatalf("rows after a rejoin = %d, want 2 (REQ-R069)", got)
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE user_id = $1 AND end_reason = 'left' AND ended_at IS NOT NULL`, joiner); got != 1 {
		t.Fatalf("left rows = %d, want 1", got)
	}
	page, err := f.rooms.Page(ctx, joiner, room.ID)
	if err != nil {
		t.Fatalf("Page after rejoin: %v", err)
	}
	if len(page.Members) != 2 {
		t.Fatalf("members after rejoin = %d, want 2 (the rejoined user is counted once)", len(page.Members))
	}
}

// TestRemovedMemberIsRefusedByOldLinkOnly covers REQ-R031, REQ-R032 and REQ-R052: a
// removal ends access at once, the link that was active at the removal is refused, and
// a link created after the removal lets the user join again.
func TestRemovedMemberIsRefusedByOldLinkOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	creator, member := ids[0], ids[1]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Trip")
	oldToken := f.createLink(ctx, t, creator, room.ID)
	f.join(ctx, t, member, oldToken)

	f.clock.advance(time.Minute)
	if err := f.members.Remove(ctx, creator, room.ID, member); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	f.clock.advance(time.Minute)

	if _, err := f.joins.Check(ctx, member, oldToken); !errors.Is(err, rooms.ErrInvitationNotValid) {
		t.Fatalf("Check with the link active at the removal: %v, want ErrInvitationNotValid", err)
	}
	if _, err := f.joins.Join(ctx, member, oldToken); !errors.Is(err, rooms.ErrInvitationNotValid) {
		t.Fatalf("Join with the link active at the removal: %v, want ErrInvitationNotValid", err)
	}
	if _, err := f.rooms.Page(ctx, member, room.ID); !errors.Is(err, rooms.ErrNotFound) {
		t.Fatalf("room page of a removed member: %v, want ErrNotFound", err)
	}

	f.clock.advance(time.Minute)
	newToken := f.createLink(ctx, t, creator, room.ID)
	if res := f.join(ctx, t, member, newToken); !res.Joined {
		t.Fatalf("join with a link created after the removal: Joined = false, want true")
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE user_id = $1 AND end_reason = 'removed'`, member); got != 1 {
		t.Fatalf("removed rows = %d, want 1 (kept as history, REQ-R069)", got)
	}
}

// TestCreatorRulesRefuseWithoutChange covers REQ-R006, REQ-R028, REQ-R029, REQ-R031 and
// REQ-R072: each refused action leaves the room and its members unchanged.
func TestCreatorRulesRefuseWithoutChange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 3)
	creator, member, outsider := ids[0], ids[1], ids[2]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Trip")
	f.join(ctx, t, member, f.createLink(ctx, t, creator, room.ID))

	cases := []struct {
		name string
		fn   func() error
		want error
	}{
		{"creator cannot leave (REQ-R028)", func() error {
			return f.members.Leave(ctx, creator, room.ID)
		}, rooms.ErrCreatorCannotLeave},
		{"creator cannot remove own user ID (REQ-R072)", func() error {
			return f.members.Remove(ctx, creator, room.ID, creator)
		}, rooms.ErrCannotRemoveCreator},
		{"removing a user who is not a member (REQ-R072)", func() error {
			return f.members.Remove(ctx, creator, room.ID, outsider)
		}, rooms.ErrNotFound},
		{"a member cannot remove another member (REQ-R031)", func() error {
			return f.members.Remove(ctx, member, room.ID, creator)
		}, rooms.ErrNotCreator},
		{"a member cannot rename (REQ-R029)", func() error {
			_, err := f.rooms.Rename(ctx, member, room.ID, "Renamed")
			return err
		}, rooms.ErrNotCreator},
		{"a member cannot delete (REQ-R030)", func() error {
			return f.rooms.Delete(ctx, member, room.ID)
		}, rooms.ErrNotCreator},
		{"a member cannot create a link (REQ-R006)", func() error {
			_, err := f.invites.Create(ctx, member, room.ID)
			return err
		}, rooms.ErrNotCreator},
		{"a non-member sees no room page (REQ-R010)", func() error {
			_, err := f.rooms.Page(ctx, outsider, room.ID)
			return err
		}, rooms.ErrNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(); !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}

	page, err := f.rooms.Page(ctx, creator, room.ID)
	if err != nil {
		t.Fatalf("Page after the refused actions: %v", err)
	}
	if page.Name != "Trip" || len(page.Members) != 2 {
		t.Fatalf("room after the refused actions = %q with %d members, want Trip with 2", page.Name, len(page.Members))
	}
}

// TestDeleteRoomHidesRoomAndLinks covers REQ-R030, REQ-R051, REQ-R069 and REQ-R070: a
// deleted room is hidden, its links stop working, its memberships end as room_deleted,
// and its rows stay.
func TestDeleteRoomHidesRoomAndLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 3)
	creator, member, late := ids[0], ids[1], ids[2]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Trip")
	token := f.createLink(ctx, t, creator, room.ID)
	f.join(ctx, t, member, token)

	if err := f.rooms.Delete(ctx, creator, room.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	for _, user := range []int64{creator, member} {
		list, err := f.rooms.List(ctx, user)
		if err != nil {
			t.Fatalf("List(user %d): %v", user, err)
		}
		if len(list) != 0 {
			t.Errorf("rooms list of user %d = %+v, want none", user, list)
		}
	}
	if _, err := f.joins.Check(ctx, member, token); !errors.Is(err, rooms.ErrInvitationNotValid) {
		t.Errorf("Check of a link to a deleted room: %v, want ErrInvitationNotValid", err)
	}
	if _, err := f.joins.Join(ctx, late, token); !errors.Is(err, rooms.ErrInvitationNotValid) {
		t.Errorf("Join of a link to a deleted room: %v, want ErrInvitationNotValid", err)
	}
	if _, err := f.rooms.Page(ctx, creator, room.ID); !errors.Is(err, rooms.ErrNotFound) {
		t.Errorf("room page of a deleted room: %v, want ErrNotFound", err)
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM rooms WHERE id = $1 AND deleted_at IS NOT NULL`, room.ID); got != 1 {
		t.Errorf("deleted room rows = %d, want 1 (REQ-R070)", got)
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND end_reason = 'room_deleted'`, room.ID); got != 2 {
		t.Errorf("memberships ended as room_deleted = %d, want 2", got)
	}
}

// TestRoomPageShowsInvitationStatusToCreatorOnly covers REQ-R055 and REQ-R015: the creator
// sees whether a link is active and when it expires, and a member sees no invitation.
func TestRoomPageShowsInvitationStatusToCreatorOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	creator, member := ids[0], ids[1]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Trip")
	f.join(ctx, t, member, f.createLink(ctx, t, creator, room.ID))

	page, err := f.rooms.Page(ctx, creator, room.ID)
	if err != nil {
		t.Fatalf("creator Page: %v", err)
	}
	if page.Invitation == nil || !page.Invitation.Active || page.Invitation.ExpiresAt == nil {
		t.Fatalf("creator invitation = %+v, want an active link with an expiry", page.Invitation)
	}
	if want := rooms.ExpiresAt(storeTime); !page.Invitation.ExpiresAt.Equal(want) {
		t.Fatalf("expiry = %v, want %v (REQ-R011)", *page.Invitation.ExpiresAt, want)
	}

	memberPage, err := f.rooms.Page(ctx, member, room.ID)
	if err != nil {
		t.Fatalf("member Page: %v", err)
	}
	if memberPage.Invitation != nil {
		t.Fatalf("member invitation = %+v, want none (REQ-R055)", memberPage.Invitation)
	}
}

// TestRoomCapRefusesTheTwentyFirstRoom covers REQ-R026: a create and a join are refused
// once the user is in 20 rooms, and a room left again frees a place.
func TestRoomCapRefusesTheTwentyFirstRoom(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	user, owner := ids[0], ids[1]
	f := newFlow(store)

	for i := range 19 {
		f.createRoom(ctx, t, user, fmt.Sprintf("Room %02d", i+1))
	}
	ownRoom := f.createRoom(ctx, t, owner, "Owner room")
	token := f.createLink(ctx, t, owner, ownRoom.ID)
	f.join(ctx, t, user, token)

	if _, err := f.rooms.Create(ctx, user, "Too many"); !errors.Is(err, rooms.ErrRoomLimitReached) {
		t.Fatalf("create as the 21st room: %v, want ErrRoomLimitReached", err)
	}
	ownerRoom2 := f.createRoom(ctx, t, owner, "Second owner room")
	token2 := f.createLink(ctx, t, owner, ownerRoom2.ID)
	if _, err := f.joins.Join(ctx, user, token2); !errors.Is(err, rooms.ErrRoomLimitReached) {
		t.Fatalf("join as the 21st room: %v, want ErrRoomLimitReached", err)
	}

	if err := f.members.Leave(ctx, user, ownRoom.ID); err != nil {
		t.Fatalf("Leave: %v", err)
	}
	if _, err := f.rooms.Create(ctx, user, "Room after a leave"); err != nil {
		t.Fatalf("create after a leave: %v", err)
	}
	if n := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships m WHERE m.user_id = $1 AND m.ended_at IS NULL`, user); n != 20 {
		t.Fatalf("active memberships = %d, want 20", n)
	}
}

// TestRoomFullRefusesTheFiftyFirstMember covers REQ-R025: the fiftieth member joins, and
// the fifty-first is refused with room_full.
func TestRoomFullRefusesTheFiftyFirstMember(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 51)
	creator := ids[0]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Full")
	seedMembers(ctx, t, store, room.ID, ids[1:49])
	token := f.createLink(ctx, t, creator, room.ID)

	if res := f.join(ctx, t, ids[49], token); !res.Joined {
		t.Fatalf("fiftieth member: Joined = false, want true")
	}
	if _, err := f.joins.Join(ctx, ids[50], token); !errors.Is(err, rooms.ErrRoomFull) {
		t.Fatalf("fifty-first member: %v, want ErrRoomFull", err)
	}
	if n := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND ended_at IS NULL`, room.ID); n != 50 {
		t.Fatalf("active members = %d, want 50", n)
	}
}

// seedMembers adds the users as active members of the room in one transaction. A test
// uses it to fill a room before its own joins, so that the room holds the creator and
// these users.
func seedMembers(ctx context.Context, t *testing.T, store *rooms.PostgresStore, roomID int64, users []int64) {
	t.Helper()
	inTx(ctx, t, store, func(tx rooms.Tx) error {
		for _, u := range users {
			if err := tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: u, Role: rooms.RoleMember, JoinedAt: storeTime}); err != nil {
				return err
			}
		}
		return nil
	})
}

// TestConcurrentJoinsToLastSeatStayWithinAcceptedOutcomes covers REQ-R057, REQ-R025 and
// AC-R024. The spec takes no lock on the member cap (ANSWER-R73), so two joins for the
// last seat may both pass the check. The accepted outcomes are: both join, and the room
// holds 51 members; or one joins and the other gets room_full.
func TestConcurrentJoinsToLastSeatStayWithinAcceptedOutcomes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 51)
	creator, joiners := ids[0], ids[49:51]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Last seat")
	seedMembers(ctx, t, store, room.ID, ids[1:49])
	token := f.createLink(ctx, t, creator, room.ID)

	results := make([]rooms.JoinResult, len(joiners))
	errs := make([]error, len(joiners))
	runConcurrently(len(joiners), func(i int) {
		results[i], errs[i] = f.joins.Join(ctx, joiners[i], token)
	})

	joined := 0
	for i, err := range errs {
		switch {
		case err == nil && results[i].Joined:
			joined++
		case err == nil:
			t.Errorf("join %d: Joined = false, want a new member", i)
		case !errors.Is(err, rooms.ErrRoomFull):
			t.Errorf("join %d: %v, want nil or ErrRoomFull", i, err)
		}
	}
	if joined < 1 || joined > len(joiners) {
		t.Fatalf("joins that passed = %d, want between 1 and %d", joined, len(joiners))
	}
	members := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND ended_at IS NULL`, room.ID)
	if members != 49+joined {
		t.Fatalf("active members = %d, want %d (49 plus the joins that passed)", members, 49+joined)
	}
	if members > 51 {
		t.Fatalf("active members = %d, want at most 51 under the accepted outcomes", members)
	}
}

// TestConcurrentCreatesNearRoomCapStayWithinAcceptedOutcomes covers REQ-R057 and REQ-R026.
// With no lock on the room cap (ANSWER-R73), two creates at 19 rooms may both pass. Each
// create either succeeds or gets room_limit_reached, and the stored rooms match the
// creates that succeeded.
func TestConcurrentCreatesNearRoomCapStayWithinAcceptedOutcomes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 1)
	user := ids[0]
	f := newFlow(store)
	for i := range 19 {
		f.createRoom(ctx, t, user, fmt.Sprintf("Room %02d", i+1))
	}

	errs := make([]error, 2)
	runConcurrently(len(errs), func(i int) {
		_, errs[i] = f.rooms.Create(ctx, user, fmt.Sprintf("Race %d", i))
	})

	created := 0
	for i, err := range errs {
		switch {
		case err == nil:
			created++
		case !errors.Is(err, rooms.ErrRoomLimitReached):
			t.Errorf("create %d: %v, want nil or ErrRoomLimitReached", i, err)
		}
	}
	if created < 1 {
		t.Fatalf("creates that passed = 0, want at least 1 at 19 rooms")
	}
	if n := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE user_id = $1 AND ended_at IS NULL`, user); n != 19+created {
		t.Fatalf("active memberships = %d, want %d", n, 19+created)
	}
}

// TestConcurrentJoinsBySameUserKeepOneActiveRow covers REQ-R077: two joins by one user at
// the same time leave one active row. One join reports Joined, and the other either
// reports no change or fails on the partial unique index. It never adds a second row.
func TestConcurrentJoinsBySameUserKeepOneActiveRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	creator, joiner := ids[0], ids[1]
	f := newFlow(store)
	room := f.createRoom(ctx, t, creator, "Double submit")
	token := f.createLink(ctx, t, creator, room.ID)

	results := make([]rooms.JoinResult, 2)
	errs := make([]error, 2)
	runConcurrently(len(errs), func(i int) {
		results[i], errs[i] = f.joins.Join(ctx, joiner, token)
	})

	joined := 0
	for i := range errs {
		if errs[i] == nil && results[i].Joined {
			joined++
		}
	}
	if joined != 1 {
		t.Fatalf("joins that added the member = %d, want exactly 1 (errors: %v, %v)", joined, errs[0], errs[1])
	}
	if n := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND user_id = $2 AND ended_at IS NULL`, room.ID, joiner); n != 1 {
		t.Fatalf("active rows of the joiner = %d, want 1", n)
	}
	if n := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND user_id = $2`, room.ID, joiner); n != 1 {
		t.Fatalf("rows of the joiner = %d, want 1", n)
	}
}

// lockedLogger is an ActionLogger that is safe for concurrent use, for the tests that
// run actions in parallel.
type lockedLogger struct {
	mu      sync.Mutex
	entries []rooms.ActionEntry
}

// LogAction records the entry.
func (l *lockedLogger) LogAction(_ context.Context, e rooms.ActionEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, e)
}

// actions returns how many entries of the action were logged.
func (l *lockedLogger) actions(a rooms.Action) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, e := range l.entries {
		if e.Action == a {
			n++
		}
	}
	return n
}

// TestConcurrentDoubleJoinByOneUserIsNoChangeForTheLoser covers REQ-R016, REQ-R077 and
// REQ-R035: two joins by one user race for the same link. The one that loses the
// active-row unique index answers joined false with no error, exactly one active row
// is stored, and the log holds one join.
func TestConcurrentDoubleJoinByOneUserIsNoChangeForTheLoser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	creator, joiner := ids[0], ids[1]
	clock := &testClock{now: storeTime}
	creatorRooms := rooms.NewRoomService(store, clock.Now)
	invites := rooms.NewInvitationService(store, clock.Now, rand.Reader, testBase)
	room, err := creatorRooms.Create(ctx, creator, "Double tap")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	inv, err := invites.Create(ctx, creator, room.ID)
	if err != nil {
		t.Fatalf("invitation Create: %v", err)
	}
	token, ok := strings.CutPrefix(inv.URL, testBase+"#")
	if !ok {
		t.Fatalf("URL %q does not start with the base address and '#'", inv.URL)
	}
	logs := &lockedLogger{}
	joins := rooms.NewJoinService(store, clock.Now, rooms.WithActionLogger(logs))

	results := make([]rooms.JoinResult, 2)
	errs := make([]error, 2)
	runConcurrently(len(errs), func(i int) {
		results[i], errs[i] = joins.Join(ctx, joiner, token)
	})

	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent join %d: unexpected error: %v", i, err)
		}
	}
	added := 0
	for i, res := range results {
		if res.RoomID != room.ID || res.RoomName != "Double tap" {
			t.Fatalf("concurrent join %d: result = %+v, want the room of the link", i, res)
		}
		if res.Joined {
			added++
		}
	}
	if added != 1 {
		t.Fatalf("joins that added the member = %d, want exactly 1", added)
	}
	if n := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND user_id = $2 AND ended_at IS NULL`, room.ID, joiner); n != 1 {
		t.Fatalf("active rows of the joiner = %d, want exactly 1", n)
	}
	if n := logs.actions(rooms.ActionJoinRoom); n != added {
		t.Fatalf("join_room log entries = %d, want %d (the loser writes none)", n, added)
	}
}
