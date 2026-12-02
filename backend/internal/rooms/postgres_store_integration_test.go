//go:build integration

package rooms_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// storeTime is the application clock of the integration tests. Every stored time is
// set from it (checkpoint 2 ACCEPT-B10).
var storeTime = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// errStoreFailure is the error a test function returns to roll a transaction back.
var errStoreFailure = errors.New("rooms integration: forced failure")

// migratedStore returns a store, and its pool, on a fresh database with every
// migration applied.
func migratedStore(t *testing.T) (*rooms.PostgresStore, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	pool := dbtest.NewPool(t, 20)
	m, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return rooms.NewPostgresStore(pool), pool
}

// letters returns an upper-case code for n. Generated names use only letters, which
// the users_name_check rule accepts, and each n gives a different code.
func letters(n int) string {
	s := ""
	for {
		s = string(rune('A'+n%26)) + s
		n /= 26
		if n == 0 {
			return s
		}
	}
}

// insertUsers adds n active accounts with the indexes first to first+n-1 and returns
// their IDs in that order.
func insertUsers(ctx context.Context, t *testing.T, pool *pgxpool.Pool, first, n int) []int64 {
	t.Helper()
	ids := make([]int64, 0, n)
	for i := first; i < first+n; i++ {
		var id int64
		err := pool.QueryRow(ctx,
			`INSERT INTO users (login, name, surname, password_hash)
			 VALUES ($1, $2, $3, $4) RETURNING id`,
			fmt.Sprintf("user%04d", i),
			"Ann"+letters(i),
			"Lee"+letters(i),
			"$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaA",
		).Scan(&id)
		if err != nil {
			t.Fatalf("insert user %d: %v", i, err)
		}
		ids = append(ids, id)
	}
	return ids
}

// softDeleteUser marks the account as soft-deleted, as an admin does (auth REQ-020).
func softDeleteUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userID int64) {
	t.Helper()
	if _, err := pool.Exec(ctx,
		`UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`, userID); err != nil {
		t.Fatalf("soft-delete user %d: %v", userID, err)
	}
}

// countRows runs a query that returns one count, with args, and returns the count.
func countRows(ctx context.Context, t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
		t.Fatalf("count query: %v", err)
	}
	return n
}

// inTx runs fn in one transaction on the store and fails the test if it errors.
func inTx(ctx context.Context, t *testing.T, s *rooms.PostgresStore, fn func(tx rooms.Tx) error) {
	t.Helper()
	if err := s.InTx(ctx, fn); err != nil {
		t.Fatalf("InTx: %v", err)
	}
}

// seedRoom stores a live room created by creator at createdAt, with the creator's
// membership row, and returns the room ID.
func seedRoom(ctx context.Context, t *testing.T, s *rooms.PostgresStore, name string, creator int64, createdAt time.Time) int64 {
	t.Helper()
	var id int64
	inTx(ctx, t, s, func(tx rooms.Tx) error {
		r, err := tx.InsertRoom(ctx, rooms.NewRoom{Name: name, CreatorUserID: creator, CreatedAt: createdAt})
		if err != nil {
			return err
		}
		id = r.ID
		return tx.InsertMembership(ctx, rooms.Membership{RoomID: id, UserID: creator, Role: rooms.RoleCreator, JoinedAt: createdAt})
	})
	return id
}

// seedMember stores an active member row of the room that joined at joinedAt.
func seedMember(ctx context.Context, t *testing.T, s *rooms.PostgresStore, roomID, userID int64, joinedAt time.Time) {
	t.Helper()
	inTx(ctx, t, s, func(tx rooms.Tx) error {
		return tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: userID, Role: rooms.RoleMember, JoinedAt: joinedAt})
	})
}

// TestInTxCommitsOnNilAndRollsBackOnError covers REQ-R056: a failed action leaves
// nothing behind, and a successful one is kept.
func TestInTxCommitsOnNilAndRollsBackOnError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := []struct {
		name     string
		fnErr    error
		wantRows int
		wantErr  bool
	}{
		{name: "commit when fn returns nil", fnErr: nil, wantRows: 1},
		{name: "roll back when fn returns an error", fnErr: errStoreFailure, wantRows: 0, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store, pool := migratedStore(t)
			users := insertUsers(ctx, t, pool, 0, 1)
			err := store.InTx(ctx, func(tx rooms.Tx) error {
				if _, err := tx.InsertRoom(ctx, rooms.NewRoom{Name: "Trip", CreatorUserID: users[0], CreatedAt: storeTime}); err != nil {
					return err
				}
				return tc.fnErr
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("InTx error = %v, want error %v", err, tc.wantErr)
			}
			if !errors.Is(err, tc.fnErr) && tc.fnErr != nil {
				t.Fatalf("InTx error = %v, want %v", err, tc.fnErr)
			}
			if got := countRows(ctx, t, pool, `SELECT count(*) FROM rooms`); got != tc.wantRows {
				t.Fatalf("rooms rows = %d, want %d", got, tc.wantRows)
			}
		})
	}
}

// TestRoomHiddenAfterDeleteAndRowKept covers REQ-R051 and REQ-R070: a deleted room is
// hidden from every read and from every write, and its row stays.
func TestRoomHiddenAfterDeleteAndRowKept(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	users := insertUsers(ctx, t, pool, 0, 1)
	roomID := seedRoom(ctx, t, store, "Trip", users[0], storeTime)

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if _, err := tx.RoomByID(ctx, roomID); err != nil {
			return fmt.Errorf("RoomByID before delete: %w", err)
		}
		return tx.SetRoomDeleted(ctx, roomID, storeTime)
	})

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if _, err := tx.RoomByID(ctx, roomID); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("RoomByID after delete = %w, want ErrNotFound", err)
		}
		if err := tx.RenameRoom(ctx, roomID, "Other"); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("RenameRoom after delete = %w, want ErrNotFound", err)
		}
		if err := tx.SetRoomDeleted(ctx, roomID, storeTime); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("SetRoomDeleted twice = %w, want ErrNotFound", err)
		}
		return nil
	})

	if got := countRows(ctx, t, pool, `SELECT count(*) FROM rooms WHERE id = $1 AND deleted_at IS NOT NULL`, roomID); got != 1 {
		t.Fatalf("deleted room rows = %d, want 1 (REQ-R070)", got)
	}
}

// TestRoomListOrderAndCounts covers REQ-R061, REQ-R009, REQ-R074 and REQ-R026: the list
// is sorted by name with halufka_ci_ai, then created_at, then room ID; it holds only
// the user's live, active memberships; and member counts skip soft-deleted accounts.
func TestRoomListOrderAndCounts(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 3)
	a, b, c := ids[0], ids[1], ids[2]
	at := func(minute int) time.Time { return storeTime.Add(time.Duration(minute) * time.Minute) }

	zeta := seedRoom(ctx, t, store, "Zeta", a, at(1))
	seedMember(ctx, t, store, zeta, b, at(2))
	seedMember(ctx, t, store, zeta, c, at(3))
	softDeleteUser(ctx, t, pool, c)

	alpha := seedRoom(ctx, t, store, "alpha", a, at(2))
	alphaUpper := seedRoom(ctx, t, store, "Alpha", a, at(3))
	eclairAccent := seedRoom(ctx, t, store, "Éclair", a, at(4))
	eclair := seedRoom(ctx, t, store, "Eclair", a, at(5))
	ezra := seedRoom(ctx, t, store, "Ezra", a, at(6))
	same1 := seedRoom(ctx, t, store, "Same", a, at(7))
	same2 := seedRoom(ctx, t, store, "Same", a, at(7))

	trip := seedRoom(ctx, t, store, "Trip", b, at(9))
	seedMember(ctx, t, store, trip, a, at(10))

	hidden := seedRoom(ctx, t, store, "Hidden", a, at(8))
	left := seedRoom(ctx, t, store, "Left", b, at(11))
	seedMember(ctx, t, store, left, a, at(12))
	seedRoom(ctx, t, store, "Other", b, at(13)) // a room A is not in

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if err := tx.EndMembership(ctx, left, a, at(14), rooms.EndLeft); err != nil {
			return err
		}
		if err := tx.EndRoomMemberships(ctx, hidden, at(15), rooms.EndRoomDeleted); err != nil {
			return err
		}
		return tx.SetRoomDeleted(ctx, hidden, at(15))
	})

	want := []struct {
		id      int64
		role    rooms.Role
		members int
	}{
		{alpha, rooms.RoleCreator, 1},
		{alphaUpper, rooms.RoleCreator, 1},
		{eclairAccent, rooms.RoleCreator, 1},
		{eclair, rooms.RoleCreator, 1},
		{ezra, rooms.RoleCreator, 1},
		{same1, rooms.RoleCreator, 1},
		{same2, rooms.RoleCreator, 1},
		{trip, rooms.RoleMember, 2},
		{zeta, rooms.RoleCreator, 2},
	}

	var got []rooms.RoomSummary
	inTx(ctx, t, store, func(tx rooms.Tx) error {
		var err error
		got, err = tx.ListRooms(ctx, a)
		return err
	})
	if len(got) != len(want) {
		t.Fatalf("ListRooms returned %d rooms, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].ID != w.id || got[i].Role != w.role || got[i].MemberCount != w.members {
			t.Errorf("row %d = %+v, want id %d role %s members %d", i, got[i], w.id, w.role, w.members)
		}
	}

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		n, err := tx.CountActiveRooms(ctx, a)
		if err != nil {
			return err
		}
		if n != len(want) {
			return fmt.Errorf("CountActiveRooms(a) = %d, want %d", n, len(want))
		}
		n, err = tx.CountActiveRooms(ctx, b)
		if err != nil {
			return err
		}
		if n != 4 {
			return fmt.Errorf("CountActiveRooms(b) = %d, want 4 (zeta, trip, other, left)", n)
		}
		return nil
	})
}

// TestActiveMembersOrderAndFilter covers REQ-R010 and REQ-R074: the creator comes first,
// then the oldest join, then the user ID; ended memberships and soft-deleted accounts
// are not listed.
func TestActiveMembersOrderAndFilter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 6)
	creator, oldest, tieOne, tieTwo, left, deleted := ids[0], ids[1], ids[2], ids[3], ids[4], ids[5]
	at := func(minute int) time.Time { return storeTime.Add(time.Duration(minute) * time.Minute) }

	// The creator's row carries a later join time than the members: the creator is
	// listed first anyway.
	roomID := seedRoom(ctx, t, store, "Order", creator, at(10))
	seedMember(ctx, t, store, roomID, tieTwo, at(5))
	seedMember(ctx, t, store, roomID, tieOne, at(5))
	seedMember(ctx, t, store, roomID, oldest, at(1))
	seedMember(ctx, t, store, roomID, left, at(2))
	seedMember(ctx, t, store, roomID, deleted, at(3))
	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.EndMembership(ctx, roomID, left, at(4), rooms.EndLeft)
	})
	softDeleteUser(ctx, t, pool, deleted)

	// The tie on joined_at is broken by user ID, lowest first.
	want := []int64{creator, oldest, min(tieOne, tieTwo), max(tieOne, tieTwo)}

	var members []rooms.MemberView
	inTx(ctx, t, store, func(tx rooms.Tx) error {
		var err error
		members, err = tx.ActiveMembers(ctx, roomID)
		return err
	})
	if len(members) != len(want) {
		t.Fatalf("ActiveMembers = %+v, want %d members", members, len(want))
	}
	for i, id := range want {
		if members[i].UserID != id {
			t.Errorf("member %d = user %d, want user %d", i, members[i].UserID, id)
		}
	}
	if members[0].Role != rooms.RoleCreator || members[0].Login != "user0000" || members[0].Name != "Ann"+letters(0) {
		t.Errorf("creator entry = %+v, want role creator with its login and name", members[0])
	}

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		n, err := tx.CountActiveMembers(ctx, roomID)
		if err != nil {
			return err
		}
		if n != len(want) {
			return fmt.Errorf("CountActiveMembers = %d, want %d", n, len(want))
		}
		return nil
	})
}

// TestSoftDeletedAccountIsNotActive covers REQ-R074: an account that is soft-deleted
// has no active membership, and its rows do not count toward a room or a user.
func TestSoftDeletedAccountIsNotActive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 2)
	roomID := seedRoom(ctx, t, store, "Trip", ids[0], storeTime)
	seedMember(ctx, t, store, roomID, ids[1], storeTime)
	softDeleteUser(ctx, t, pool, ids[1])

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if _, err := tx.ActiveMembership(ctx, roomID, ids[1]); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("ActiveMembership of a deleted account = %w, want ErrNotFound", err)
		}
		n, err := tx.CountActiveMembers(ctx, roomID)
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("CountActiveMembers = %d, want 1", n)
		}
		n, err = tx.CountActiveRooms(ctx, ids[1])
		if err != nil {
			return err
		}
		if n != 0 {
			return fmt.Errorf("CountActiveRooms of a deleted account = %d, want 0", n)
		}
		return nil
	})
}

// TestInvitationStoresDigestOnly covers REQ-R049: the table keeps the SHA-256 digest of
// the token, and the token text is not stored in any column.
func TestInvitationStoresDigestOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 1)
	roomID := seedRoom(ctx, t, store, "Trip", ids[0], storeTime)

	token, err := rooms.NewToken(rand.Reader)
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	hash, err := rooms.TokenHash(token)
	if err != nil {
		t.Fatalf("TokenHash: %v", err)
	}
	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomID, TokenHash: hash, CreatedAt: storeTime, ExpiresAt: rooms.ExpiresAt(storeTime),
		})
	})

	// The token is 32 bytes in base64url without padding (REQ-R049).
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("decoding token: %v", err)
	}
	digest := sha256.Sum256(raw)
	if digest != hash {
		t.Fatalf("TokenHash is not the SHA-256 of the token bytes")
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_invitations WHERE token_hash = $1`, digest[:]); got != 1 {
		t.Fatalf("rows with the digest = %d, want 1", got)
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_invitations WHERE token_hash = convert_to($1, 'UTF8')`, token); got != 0 {
		t.Fatalf("rows with the token text = %d, want 0", got)
	}
}

// TestInvitationLifecycle covers REQ-R011, REQ-R013 to REQ-R015 and REQ-R032: one
// unrevoked link per room, revoke, the expiry rule, and the lookup by digest.
func TestInvitationLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 1)
	roomID := seedRoom(ctx, t, store, "Trip", ids[0], storeTime)
	h1 := digestOf(t)
	h2 := digestOf(t)

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomID, TokenHash: h1, CreatedAt: storeTime, ExpiresAt: rooms.ExpiresAt(storeTime),
		})
	})
	err := store.InTx(ctx, func(tx rooms.Tx) error {
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomID, TokenHash: h2, CreatedAt: storeTime, ExpiresAt: rooms.ExpiresAt(storeTime),
		})
	})
	if err == nil {
		t.Fatal("second unrevoked link of one room was stored; want the one-unrevoked index to refuse it (REQ-R015)")
	}

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if err := tx.RevokeInvitations(ctx, roomID, storeTime.Add(time.Minute)); err != nil {
			return err
		}
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomID, TokenHash: h2, CreatedAt: storeTime.Add(time.Minute), ExpiresAt: rooms.ExpiresAt(storeTime.Add(time.Minute)),
		})
	})

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		first, err := tx.InvitationByHash(ctx, h1)
		if err != nil {
			return fmt.Errorf("InvitationByHash(first): %w", err)
		}
		if !first.Revoked {
			return errors.New("the revoked first link is not marked revoked")
		}
		second, err := tx.InvitationByHash(ctx, h2)
		if err != nil {
			return fmt.Errorf("InvitationByHash(second): %w", err)
		}
		if second.Revoked || second.RoomID != roomID {
			return fmt.Errorf("second link = %+v, want unrevoked in room %d", second, roomID)
		}
		if _, err := tx.InvitationByHash(ctx, digestOf(t)); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("unknown digest = %w, want ErrNotFound", err)
		}
		return nil
	})

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		expires, err := tx.ActiveInvitationExpiry(ctx, roomID, storeTime.Add(time.Hour))
		if err != nil {
			return fmt.Errorf("ActiveInvitationExpiry before expiry: %w", err)
		}
		if !expires.Equal(rooms.ExpiresAt(storeTime.Add(time.Minute))) {
			return fmt.Errorf("expiry = %v, want 7 days after the second link", expires)
		}
		if _, err := tx.ActiveInvitationExpiry(ctx, roomID, storeTime.Add(8*24*time.Hour)); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("ActiveInvitationExpiry after expiry = %w, want ErrNotFound", err)
		}
		return nil
	})

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.SetRoomDeleted(ctx, roomID, storeTime)
	})
	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if _, err := tx.ActiveInvitationExpiry(ctx, roomID, storeTime.Add(time.Hour)); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("ActiveInvitationExpiry of a deleted room = %w, want ErrNotFound", err)
		}
		return nil
	})
}

// digestOf returns the digest of a new random token.
func digestOf(t *testing.T) [sha256.Size]byte {
	t.Helper()
	token, err := rooms.NewToken(rand.Reader)
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	hash, err := rooms.TokenHash(token)
	if err != nil {
		t.Fatalf("TokenHash: %v", err)
	}
	return hash
}

// TestInsertInvitationErrorsHideDigest covers REQ-R036 and REQ-R049: a link is stored
// unrevoked only, and a refused insert reports an error that carries neither the token
// digest nor its bytes.
func TestInsertInvitationErrorsHideDigest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 1)
	roomA := seedRoom(ctx, t, store, "Trip", ids[0], storeTime)
	roomB := seedRoom(ctx, t, store, "Other", ids[0], storeTime)
	hash := digestOf(t)

	err := store.InTx(ctx, func(tx rooms.Tx) error {
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomA, TokenHash: hash, CreatedAt: storeTime, ExpiresAt: rooms.ExpiresAt(storeTime), Revoked: true,
		})
	})
	if err == nil {
		t.Fatal("a revoked link was stored by InsertInvitation; want an error")
	}

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomA, TokenHash: hash, CreatedAt: storeTime, ExpiresAt: rooms.ExpiresAt(storeTime),
		})
	})
	err = store.InTx(ctx, func(tx rooms.Tx) error {
		return tx.InsertInvitation(ctx, rooms.Invitation{
			RoomID: roomB, TokenHash: hash, CreatedAt: storeTime, ExpiresAt: rooms.ExpiresAt(storeTime),
		})
	})
	if err == nil {
		t.Fatal("a second row with one digest was stored; want the digest index to refuse it")
	}
	hexDigest := hex.EncodeToString(hash[:])
	for _, form := range []string{hexDigest, `\x` + hexDigest} {
		if strings.Contains(err.Error(), form) {
			t.Fatalf("error text carries the digest (%q): %v", form, err)
		}
	}
}

// TestMembershipRowsAndUniqueRules covers REQ-R069, REQ-R077 and ACCEPT-B9: one active row
// per user and room, one creator row per room, and a rejoin adds a row.
func TestMembershipRowsAndUniqueRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 3)
	creator, member, other := ids[0], ids[1], ids[2]
	roomID := seedRoom(ctx, t, store, "Trip", creator, storeTime)

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: member, Role: rooms.RoleMember, JoinedAt: storeTime})
	})

	cases := []struct {
		name string
		fn   func(tx rooms.Tx) error
	}{
		{"second creator row is refused (ACCEPT-B9)", func(tx rooms.Tx) error {
			return tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: other, Role: rooms.RoleCreator, JoinedAt: storeTime})
		}},
		{"second active row for the same user is refused (REQ-R077)", func(tx rooms.Tx) error {
			return tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: member, Role: rooms.RoleMember, JoinedAt: storeTime})
		}},
	}
	for _, tc := range cases {
		err := store.InTx(ctx, tc.fn)
		if err == nil {
			t.Errorf("%s: insert succeeded, want an error", tc.name)
		}
	}

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if err := tx.EndMembership(ctx, roomID, member, storeTime.Add(time.Minute), rooms.EndLeft); err != nil {
			return fmt.Errorf("EndMembership: %w", err)
		}
		if err := tx.EndMembership(ctx, roomID, member, storeTime.Add(2*time.Minute), rooms.EndLeft); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("EndMembership with no active row = %w, want ErrNotFound", err)
		}
		if _, err := tx.RemovalTime(ctx, roomID, member); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("RemovalTime after a leave = %w, want ErrNotFound (a leave is not a removal)", err)
		}
		// A rejoin adds a new row and keeps the earlier one (REQ-R077).
		return tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: member, Role: rooms.RoleMember, JoinedAt: storeTime.Add(3 * time.Minute)})
	})

	rows := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND user_id = $2`, roomID, member)
	if rows != 2 {
		t.Fatalf("membership rows of the rejoined user = %d, want 2 (history kept, REQ-R069)", rows)
	}
	ended := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND user_id = $2 AND end_reason = 'left'`, roomID, member)
	if ended != 1 {
		t.Fatalf("ended rows with end_reason left = %d, want 1", ended)
	}
}

// TestRemovalTimeIsLatestRemoval covers REQ-R031: the refusal of an old link uses the
// latest removal of the user in the room.
func TestRemovalTimeIsLatestRemoval(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 3)
	creator, member, bystander := ids[0], ids[1], ids[2]
	roomID := seedRoom(ctx, t, store, "Trip", creator, storeTime)
	first := storeTime.Add(time.Minute)
	latest := storeTime.Add(5 * time.Minute)

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		if err := tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: member, Role: rooms.RoleMember, JoinedAt: storeTime}); err != nil {
			return err
		}
		if err := tx.EndMembership(ctx, roomID, member, first, rooms.EndRemoved); err != nil {
			return err
		}
		if err := tx.InsertMembership(ctx, rooms.Membership{RoomID: roomID, UserID: member, Role: rooms.RoleMember, JoinedAt: storeTime.Add(2 * time.Minute)}); err != nil {
			return err
		}
		return tx.EndMembership(ctx, roomID, member, latest, rooms.EndRemoved)
	})

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		got, err := tx.RemovalTime(ctx, roomID, member)
		if err != nil {
			return fmt.Errorf("RemovalTime: %w", err)
		}
		if !got.Equal(latest) {
			return fmt.Errorf("RemovalTime = %v, want the latest removal %v", got, latest)
		}
		if _, err := tx.RemovalTime(ctx, roomID, bystander); !errors.Is(err, rooms.ErrNotFound) {
			return fmt.Errorf("RemovalTime of a user never removed = %w, want ErrNotFound", err)
		}
		return nil
	})
}

// TestEndRoomMembershipsKeepsRows covers REQ-R051, REQ-R069 and REQ-R070: ending the
// memberships of a deleted room keeps every row and records room_deleted.
func TestEndRoomMembershipsKeepsRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, pool := migratedStore(t)
	ids := insertUsers(ctx, t, pool, 0, 3)
	roomID := seedRoom(ctx, t, store, "Trip", ids[0], storeTime)
	seedMember(ctx, t, store, roomID, ids[1], storeTime)
	seedMember(ctx, t, store, roomID, ids[2], storeTime)

	inTx(ctx, t, store, func(tx rooms.Tx) error {
		return tx.EndRoomMemberships(ctx, roomID, storeTime.Add(time.Minute), rooms.EndRoomDeleted)
	})

	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1`, roomID); got != 3 {
		t.Fatalf("membership rows = %d, want 3 (REQ-R070)", got)
	}
	if got := countRows(ctx, t, pool, `SELECT count(*) FROM room_memberships WHERE room_id = $1 AND end_reason = 'room_deleted' AND ended_at IS NOT NULL`, roomID); got != 3 {
		t.Fatalf("rows ended as room_deleted = %d, want 3 (REQ-R069)", got)
	}
}
