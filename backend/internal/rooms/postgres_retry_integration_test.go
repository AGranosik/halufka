//go:build integration

package rooms_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// raceNow is the application clock of the retry tests.
func raceNow() time.Time {
	return storeTime.Add(time.Hour)
}

// beginWithWrite opens a transaction on pool, runs the write in it, and returns it open. The
// write takes the row lock of the rows it changes. The transaction is rolled back when the
// test ends, unless the test commits it first.
func beginWithWrite(ctx context.Context, t *testing.T, pool *pgxpool.Pool, write string, args ...any) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.Background()) })
	if _, err := tx.Exec(ctx, write, args...); err != nil {
		t.Fatalf("concurrent write: %v", err)
	}
	return tx
}

// waitForLockWait returns once a session of the test database waits on a lock. The action under
// test has then taken its snapshot and is blocked on the row that the concurrent write holds.
func waitForLockWait(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for countRows(ctx, t, pool,
		`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no session of the action waited on a lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// commitWhileBlocked runs action, waits until it is blocked on the row that holder wrote, commits
// holder, and returns the error of action. The commit makes the first attempt of action fail with
// SQLSTATE 40001 at REPEATABLE READ, because the row changed after the attempt's snapshot.
func commitWhileBlocked(ctx context.Context, t *testing.T, pool *pgxpool.Pool, holder pgx.Tx, action func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- action() }()
	waitForLockWait(ctx, t, pool)
	if err := holder.Commit(ctx); err != nil {
		t.Fatalf("commit of the concurrent write: %v", err)
	}
	select {
	case err := <-done:
		return err
	case <-time.After(30 * time.Second):
		t.Fatal("the action did not finish after the concurrent write committed")
		return nil
	}
}

// membershipEndReason returns the end reason of the latest membership of userID in roomID, and
// whether that membership has ended.
func membershipEndReason(ctx context.Context, t *testing.T, pool *pgxpool.Pool, roomID, userID int64) (string, bool) {
	t.Helper()
	var reason *string
	if err := pool.QueryRow(ctx,
		`SELECT end_reason FROM room_memberships WHERE room_id = $1 AND user_id = $2 ORDER BY id DESC LIMIT 1`,
		roomID, userID).Scan(&reason); err != nil {
		t.Fatalf("reading membership of %d: %v", userID, err)
	}
	if reason == nil {
		return "", false
	}
	return *reason, true
}

// roomDeletedOnPostgres reports whether the room row has a deleted_at (REQ-R051).
func roomDeletedOnPostgres(ctx context.Context, t *testing.T, pool *pgxpool.Pool, roomID int64) bool {
	t.Helper()
	var deletedAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT deleted_at FROM rooms WHERE id = $1`, roomID).Scan(&deletedAt); err != nil {
		t.Fatalf("reading room %d: %v", roomID, err)
	}
	return deletedAt != nil
}

// TestRoomChangeRetriesAfterAConcurrentCommit covers REQ-R027, REQ-R030, REQ-R031 and REQ-R056 on
// the real tables. Another transaction changes a room row that the room change writes, and commits
// after the change has taken its snapshot. The first attempt fails with SQLSTATE 40001 at that row.
// The retry takes a new snapshot, sees the committed change, and the room change succeeds with the
// writes of the retry only. The conflicts are on the rooms' own rows: no event row takes part
// (REQ-E028 to REQ-E030).
func TestRoomChangeRetriesAfterAConcurrentCommit(t *testing.T) {
	t.Parallel()

	t.Run("a leave whose membership write is overtaken by a concurrent write succeeds on the retry", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		s, pool := migratedStore(t)
		ids := insertUsers(ctx, t, pool, 0, 2)
		creator, bob := ids[0], ids[1]
		room := seedRoom(ctx, t, s, "Leave race", creator, storeTime)
		seedMember(ctx, t, s, room, bob, storeTime)
		holder := beginWithWrite(ctx, t, pool,
			`UPDATE room_memberships SET joined_at = joined_at WHERE room_id = $1 AND user_id = $2`, room, bob)

		err := commitWhileBlocked(ctx, t, pool, holder, func() error {
			return rooms.NewMembershipService(s, raceNow).Leave(ctx, bob, room)
		})

		if err != nil {
			t.Fatalf("Leave after a concurrent write: %v, want success after the retry", err)
		}
		if reason, ended := membershipEndReason(ctx, t, pool, room, bob); !ended || reason != "left" {
			t.Fatalf("end of Bob's membership = %q (ended %v), want left", reason, ended)
		}
	})

	t.Run("a removal whose membership write is overtaken by a concurrent write succeeds on the retry", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		s, pool := migratedStore(t)
		ids := insertUsers(ctx, t, pool, 0, 2)
		creator, bob := ids[0], ids[1]
		room := seedRoom(ctx, t, s, "Remove race", creator, storeTime)
		seedMember(ctx, t, s, room, bob, storeTime)
		holder := beginWithWrite(ctx, t, pool,
			`UPDATE room_memberships SET joined_at = joined_at WHERE room_id = $1 AND user_id = $2`, room, bob)

		err := commitWhileBlocked(ctx, t, pool, holder, func() error {
			return rooms.NewMembershipService(s, raceNow).Remove(ctx, creator, room, bob)
		})

		if err != nil {
			t.Fatalf("Remove after a concurrent write: %v, want success after the retry", err)
		}
		if reason, ended := membershipEndReason(ctx, t, pool, room, bob); !ended || reason != "removed" {
			t.Fatalf("end of Bob's membership = %q (ended %v), want removed", reason, ended)
		}
	})

	t.Run("a room delete whose room write is overtaken by a concurrent write succeeds on the retry", func(t *testing.T) {
		t.Parallel()
		ctx := t.Context()
		s, pool := migratedStore(t)
		ids := insertUsers(ctx, t, pool, 0, 2)
		creator, bob := ids[0], ids[1]
		room := seedRoom(ctx, t, s, "Delete race", creator, storeTime)
		seedMember(ctx, t, s, room, bob, storeTime)
		holder := beginWithWrite(ctx, t, pool, `UPDATE rooms SET name = name WHERE id = $1`, room)

		err := commitWhileBlocked(ctx, t, pool, holder, func() error {
			return rooms.NewRoomService(s, raceNow).Delete(ctx, creator, room)
		})

		if err != nil {
			t.Fatalf("Delete after a concurrent write: %v, want success after the retry", err)
		}
		if !roomDeletedOnPostgres(ctx, t, pool, room) {
			t.Fatal("the room is live after the room delete")
		}
		if reason, ended := membershipEndReason(ctx, t, pool, room, bob); !ended || reason != "room_deleted" {
			t.Fatalf("end of Bob's membership = %q (ended %v), want room_deleted", reason, ended)
		}
	})
}
