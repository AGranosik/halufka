package rooms_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/AGranosik/halufka/backend/internal/rooms"
)

// errConflict is a serialization failure (SQLSTATE 40001) as the store passes it up: the
// PostgreSQL error, wrapped the way PostgresStore wraps its errors.
var errConflict = fmt.Errorf("committing transaction: %w",
	&pgconn.PgError{Code: "40001", Message: "could not serialize access due to concurrent update"})

// errDeadlock is a deadlock (SQLSTATE 40P01). It is another failure, and it is not retried.
var errDeadlock = fmt.Errorf("committing transaction: %w", &pgconn.PgError{Code: "40P01", Message: "deadlock detected"})

// conflictStore is a rooms.Store over a fakeStore whose first failures transactions fail
// with err at the write named by op. The failing write comes after the writes of the same
// attempt that precede it, so the attempt has written part of its change when it fails, as
// a real conflict at that point would leave it. attempts counts the transactions run.
type conflictStore struct {
	inner    *fakeStore
	op       string
	err      error
	failures int
	attempts int
}

// InTx runs fn in one transaction. While failures is not zero, the transaction fails at op.
func (s *conflictStore) InTx(ctx context.Context, fn func(rooms.Tx) error) error {
	s.attempts++
	fail := s.failures > 0
	if fail {
		s.failures--
	}
	return s.inner.InTx(ctx, func(tx rooms.Tx) error {
		if !fail {
			return fn(tx)
		}
		return fn(conflictTx{Tx: tx, op: s.op, err: s.err})
	})
}

// conflictTx is the transaction of a conflictStore. Its write named by op fails with err.
type conflictTx struct {
	rooms.Tx
	op  string
	err error
}

func (t conflictTx) EndMembership(ctx context.Context, roomID, userID int64, at time.Time, reason rooms.EndReason) error {
	if t.op == "EndMembership" {
		return t.err
	}
	return t.Tx.EndMembership(ctx, roomID, userID, at, reason)
}

func (t conflictTx) EndRoomMemberships(ctx context.Context, roomID int64, at time.Time, reason rooms.EndReason) error {
	if t.op == "EndRoomMemberships" {
		return t.err
	}
	return t.Tx.EndRoomMemberships(ctx, roomID, at, reason)
}

// roomAction is one room action that retries its transaction on a serialization failure:
// a leave, a removal or a room delete. The actor is userAlice in each one, so that the HTTP
// route can run it with the session of userAlice.
type roomAction struct {
	name string
	// lastWrite is the store write that ends the action. The conflict is raised there, on the
	// room's own rows (REQ-R056).
	lastWrite string
	// seed adds the room and its members to the store, and returns the room ID.
	seed func(s *fakeStore) int64
	// run runs the action through the service over store, and logs it with opt.
	run func(ctx context.Context, store rooms.Store, roomID int64, opt rooms.Option) error
	// request returns the HTTP method and path of the action on roomID.
	request func(roomID int64) (method, path string)
	// calls are the store writes of a successful run, in order.
	calls func(roomID int64) []string
	// entry is the log entry of a successful run.
	entry func(roomID int64) rooms.ActionEntry
	// done reports whether the change of a successful run is in the store.
	done func(s *fakeStore, roomID int64) bool
}

// roomActions returns the three room actions that retry (REQ-R031, REQ-R030, REQ-R027).
func roomActions() []roomAction {
	return []roomAction{
		{
			name:      "leave",
			lastWrite: "EndMembership",
			seed: func(s *fakeStore) int64 {
				trip := s.seedRoom("Trip", userBob)
				s.seedMember(trip, userAlice)
				return trip
			},
			run: func(ctx context.Context, store rooms.Store, roomID int64, opt rooms.Option) error {
				return rooms.NewMembershipService(store, (&fakeClock{now: testNow}).Now, opt).Leave(ctx, userAlice, roomID)
			},
			request: func(roomID int64) (string, string) {
				return http.MethodPost, fmt.Sprintf("/api/v1/rooms/%d/leave", roomID)
			},
			calls: func(roomID int64) []string {
				return []string{
					fmt.Sprintf("membership room=%d user=%d reason=left", roomID, userAlice),
				}
			},
			entry: func(roomID int64) rooms.ActionEntry {
				return wantEntry(userAlice, rooms.ActionLeaveRoom, roomID)
			},
			done: func(s *fakeStore, roomID int64) bool {
				_, active := s.activeRole(roomID, userAlice)
				return !active
			},
		},
		{
			name:      "remove member",
			lastWrite: "EndMembership",
			seed: func(s *fakeStore) int64 {
				trip := s.seedRoom("Trip", userAlice)
				s.seedMember(trip, userBob)
				return trip
			},
			run: func(ctx context.Context, store rooms.Store, roomID int64, opt rooms.Option) error {
				return rooms.NewMembershipService(store, (&fakeClock{now: testNow}).Now, opt).Remove(ctx, userAlice, roomID, userBob)
			},
			request: func(roomID int64) (string, string) {
				return http.MethodDelete, fmt.Sprintf("/api/v1/rooms/%d/members/%d", roomID, userBob)
			},
			calls: func(roomID int64) []string {
				return []string{
					fmt.Sprintf("membership room=%d user=%d reason=removed", roomID, userBob),
				}
			},
			entry: func(roomID int64) rooms.ActionEntry {
				return wantRemoval(userAlice, roomID, userBob)
			},
			done: func(s *fakeStore, roomID int64) bool {
				_, active := s.activeRole(roomID, userBob)
				return !active
			},
		},
		{
			name:      "delete room",
			lastWrite: "EndRoomMemberships",
			seed: func(s *fakeStore) int64 {
				trip := s.seedRoom("Trip", userAlice)
				s.seedMember(trip, userBob)
				return trip
			},
			run: func(ctx context.Context, store rooms.Store, roomID int64, opt rooms.Option) error {
				return rooms.NewRoomService(store, (&fakeClock{now: testNow}).Now, opt).Delete(ctx, userAlice, roomID)
			},
			request: func(roomID int64) (string, string) {
				return http.MethodDelete, fmt.Sprintf("/api/v1/rooms/%d", roomID)
			},
			calls: func(roomID int64) []string {
				return []string{
					fmt.Sprintf("room-memberships room=%d reason=room_deleted", roomID),
				}
			},
			entry: func(roomID int64) rooms.ActionEntry {
				return wantEntry(userAlice, rooms.ActionDeleteRoom, roomID)
			},
			done: func(s *fakeStore, roomID int64) bool {
				return s.roomDeleted(roomID)
			},
		},
	}
}

// newConflictRun seeds a fake store with action and wraps it in a conflictStore that fails
// the first failures transactions with injected at the action's last write.
func newConflictRun(action roomAction, failures int, injected error) (*fakeStore, *conflictStore, int64) {
	fake := newFakeStore()
	roomID := action.seed(fake)
	conflict := &conflictStore{inner: fake, op: action.lastWrite, err: injected, failures: failures}
	return fake, conflict, roomID
}

// roomRun is the outcome of one action run over a conflictStore.
type roomRun struct {
	action   roomAction
	fake     *fakeStore
	conflict *conflictStore
	roomID   int64
	log      *capturingLogger
	before   fakeData
	err      error
}

// runRoomAction runs action through the services over a conflictStore.
func runRoomAction(t *testing.T, action roomAction, failures int, injected error) roomRun {
	t.Helper()
	fake, conflict, roomID := newConflictRun(action, failures, injected)
	log := &capturingLogger{}
	before := fake.snapshot()
	err := action.run(t.Context(), conflict, roomID, rooms.WithActionLogger(log))
	return roomRun{action: action, fake: fake, conflict: conflict, roomID: roomID, log: log, before: before, err: err}
}

// checkSucceeded fails the test unless the run succeeded after attempts transactions, with
// the writes of one successful attempt only and one log entry.
func (r roomRun) checkSucceeded(t *testing.T, attempts int) {
	t.Helper()
	if r.err != nil {
		t.Fatalf("error = %v, want nil", r.err)
	}
	r.checkAttempts(t, attempts)
	checkCalls(t, r.fake, r.action.calls(r.roomID))
	if !r.action.done(r.fake, r.roomID) {
		t.Fatal("the change of the action is not in the store")
	}
	checkEntries(t, r.log, r.action.entry(r.roomID))
}

// checkUnchanged fails the test unless the run failed after attempts transactions, with the
// store unchanged and no log entry (REQ-R056).
func (r roomRun) checkUnchanged(t *testing.T, attempts int) {
	t.Helper()
	if r.err == nil {
		t.Fatal("error = nil, want a failure")
	}
	r.checkAttempts(t, attempts)
	if !reflect.DeepEqual(r.fake.snapshot(), r.before) {
		t.Fatal("the store changed although the action failed")
	}
	checkEntries(t, r.log)
}

// checkAttempts fails the test unless the run made exactly attempts transactions.
func (r roomRun) checkAttempts(t *testing.T, attempts int) {
	t.Helper()
	if r.conflict.attempts != attempts {
		t.Fatalf("transactions = %d, want %d", r.conflict.attempts, attempts)
	}
}

// isSerializationFailure reports whether err carries SQLSTATE 40001.
func isSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40001"
}

// TestRoomActionRetriesSerializationFailures covers the retry of a room leave, removal and
// delete when its transaction fails with SQLSTATE 40001 (REQ-R027, REQ-R030, REQ-R031,
// REQ-R056). The conflict is on the room's own rows, and no event row takes part. The action
// runs at most three times, and a failed attempt
// leaves nothing behind. Any other failure is returned at once.
func TestRoomActionRetriesSerializationFailures(t *testing.T) {
	t.Parallel()
	for _, action := range roomActions() {
		t.Run(action.name, func(t *testing.T) {
			t.Parallel()

			t.Run("a first attempt that succeeds runs once", func(t *testing.T) {
				t.Parallel()
				runRoomAction(t, action, 0, nil).checkSucceeded(t, 1)
			})

			t.Run("two serialization failures, then success: two retries, and only the successful attempt's writes remain", func(t *testing.T) {
				t.Parallel()
				runRoomAction(t, action, 2, errConflict).checkSucceeded(t, 3)
			})

			t.Run("three serialization failures: the last one is returned and nothing changes", func(t *testing.T) {
				t.Parallel()
				r := runRoomAction(t, action, 3, errConflict)
				r.checkUnchanged(t, 3)
				if !isSerializationFailure(r.err) {
					t.Fatalf("error = %v, want the serialization failure of the last attempt", r.err)
				}
			})

			t.Run("a deadlock is not retried", func(t *testing.T) {
				t.Parallel()
				r := runRoomAction(t, action, 3, errDeadlock)
				r.checkUnchanged(t, 1)
				if !errors.Is(r.err, errDeadlock) {
					t.Fatalf("error = %v, want the deadlock", r.err)
				}
			})

			t.Run("a plain failure is not retried", func(t *testing.T) {
				t.Parallel()
				r := runRoomAction(t, action, 3, errBoom)
				r.checkUnchanged(t, 1)
				if !errors.Is(r.err, errBoom) {
					t.Fatalf("error = %v, want the plain failure", r.err)
				}
			})
		})
	}
}

// TestRoomActionAfterThreeConflictsAnswersInternalError covers the answer of a room route whose
// three attempts all hit a serialization failure: the generic 500 with the internal code, no
// store text in the body (REQ-R036, spec section 7.2), and nothing changed.
func TestRoomActionAfterThreeConflictsAnswersInternalError(t *testing.T) {
	t.Parallel()
	for _, action := range roomActions() {
		t.Run(action.name, func(t *testing.T) {
			t.Parallel()
			fake, conflict, roomID := newConflictRun(action, 3, errConflict)
			before := fake.snapshot()
			e := newRouteEnvOver(t, conflict)
			method, path := action.request(roomID)

			rec := e.send(signedIn(method, path, ""))

			assertResponse(t, rec, expect{status: http.StatusInternalServerError, code: "internal", message: textServer})
			for _, leak := range []string{"serialize", "SQLSTATE", "40001"} {
				if strings.Contains(rec.Body.String(), leak) {
					t.Fatalf("response body %q carries the store error text %q", rec.Body.String(), leak)
				}
			}
			if conflict.attempts != 3 {
				t.Fatalf("transactions = %d, want 3", conflict.attempts)
			}
			if !reflect.DeepEqual(fake.snapshot(), before) {
				t.Fatal("the store changed although the action failed")
			}
		})
	}
}
