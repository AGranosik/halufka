//go:build integration

package events_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// dbNow is the application clock of the integration tests. Every stored time is set from it.
var dbNow = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

// migratedPool returns a pool on a fresh database with every migration applied.
func migratedPool(t *testing.T, maxConns int32) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.NewPool(t, maxConns)
	m, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(t.Context()); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return pool
}

// letters returns an upper-case code for n, so that generated names are unique and pass
// the name rules of the users and rooms tables.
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

// insertUser adds an active account with a unique login and returns its ID.
func insertUser(t *testing.T, pool *pgxpool.Pool, n int) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(t.Context(),
		`INSERT INTO users (login, name, surname, password_hash)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		fmt.Sprintf("user%04d", n),
		"Ann"+letters(n),
		"Lee"+letters(n),
		"$argon2id$v=19$m=19456,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNoaGFzaA",
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert user %d: %v", n, err)
	}
	return id
}

// softDeleteUser marks the account as soft-deleted, as an admin does (auth REQ-020).
func softDeleteUser(t *testing.T, pool *pgxpool.Pool, userID int64) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`, userID); err != nil {
		t.Fatalf("soft-delete user %d: %v", userID, err)
	}
}

// seedRoom stores a live room with the creator's membership and the given active members,
// and returns the room ID. The memberships were joined at memberSince, before the events
// and participations of the tests, so those rows are counted (REQ-E081, condition (e)).
func seedRoom(t *testing.T, pool *pgxpool.Pool, name string, creator int64, members ...int64) int64 {
	t.Helper()
	var roomID int64
	err := pool.QueryRow(t.Context(),
		`INSERT INTO rooms (name, creator_user_id, created_at) VALUES ($1, $2, $3) RETURNING id`,
		name, creator, memberSince).Scan(&roomID)
	if err != nil {
		t.Fatalf("insert room: %v", err)
	}
	for _, u := range append([]int64{creator}, members...) {
		role := "member"
		if u == creator {
			role = "creator"
		}
		if _, err := pool.Exec(t.Context(),
			`INSERT INTO room_memberships (room_id, user_id, role, joined_at) VALUES ($1, $2, $3, $4)`,
			roomID, u, role, memberSince); err != nil {
			t.Fatalf("insert membership of %d: %v", u, err)
		}
	}
	return roomID
}

// inTx runs fn in one transaction of the store and fails the test if it errors.
func inTx(t *testing.T, s *events.PostgresStore, fn func(tx events.Tx) error) {
	t.Helper()
	if err := s.InTx(t.Context(), fn); err != nil {
		t.Fatalf("InTx: %v", err)
	}
}

// countWhere returns the number of rows that the query counts, with args.
func countWhere(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count query: %v", err)
	}
	return n
}

func TestPostgresStoreInTxCommitsAndRollsBack(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	s := events.NewPostgresStore(pool)
	creator := insertUser(t, pool, 1)
	roomID := seedRoom(t, pool, "Trip", creator)

	t.Run("a nil result commits the writes", func(t *testing.T) {
		t.Parallel()
		inTx(t, s, func(tx events.Tx) error {
			_, err := tx.InsertEvent(t.Context(), events.NewEvent{RoomID: roomID, Name: "Commit", StartsAt: dbNow.Add(time.Hour), MaximumUsers: 3, CreatedAt: dbNow})
			return err
		})
		if n := countWhere(t, pool, `SELECT count(*) FROM events WHERE room_id = $1 AND name = 'Commit'`, roomID); n != 1 {
			t.Fatalf("committed events = %d, want 1", n)
		}
	})

	t.Run("an error rolls the writes back (REQ-E074)", func(t *testing.T) {
		t.Parallel()
		errForced := errors.New("forced failure")
		err := s.InTx(t.Context(), func(tx events.Tx) error {
			if _, err := tx.InsertEvent(t.Context(), events.NewEvent{RoomID: roomID, Name: "Rollback", StartsAt: dbNow.Add(time.Hour), MaximumUsers: 3, CreatedAt: dbNow}); err != nil {
				return err
			}
			return errForced
		})
		if !errors.Is(err, errForced) {
			t.Fatalf("InTx error = %v, want the forced failure", err)
		}
		if n := countWhere(t, pool, `SELECT count(*) FROM events WHERE room_id = $1 AND name = 'Rollback'`, roomID); n != 0 {
			t.Fatalf("events after the rollback = %d, want none", n)
		}
	})
}

func TestPostgresStoreMembershipAndRules(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 10)
	s := events.NewPostgresStore(pool)
	creator := insertUser(t, pool, 10)
	anna := insertUser(t, pool, 11)
	roomID := seedRoom(t, pool, "Trip", creator, anna)

	t.Run("an active member passes; a soft-deleted account and a deleted room do not (REQ-E015, REQ-E032)", func(t *testing.T) {
		t.Parallel()
		s := events.NewPostgresStore(pool)
		var err error
		inTx(t, s, func(tx events.Tx) error { err = tx.ActiveMember(t.Context(), roomID, anna); return nil })
		if err != nil {
			t.Fatalf("ActiveMember of Anna: %v", err)
		}
		gone := insertUser(t, pool, 12)
		goneRoom := seedRoom(t, pool, "Gone", creator, gone)
		softDeleteUser(t, pool, gone)
		inTx(t, s, func(tx events.Tx) error { err = tx.ActiveMember(t.Context(), goneRoom, gone); return nil })
		if !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("ActiveMember of a soft-deleted account = %v, want ErrNotFound", err)
		}
		if _, err := pool.Exec(t.Context(), `UPDATE rooms SET deleted_at = now() WHERE id = $1`, goneRoom); err != nil {
			t.Fatalf("delete room: %v", err)
		}
		inTx(t, s, func(tx events.Tx) error { err = tx.ActiveMember(t.Context(), goneRoom, creator); return nil })
		if !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("ActiveMember in a deleted room = %v, want ErrNotFound", err)
		}
	})

	t.Run("the database keeps one active participation per user and event (REQ-E023)", func(t *testing.T) {
		t.Parallel()
		var eventID int64
		inTx(t, s, func(tx events.Tx) error {
			id, err := tx.InsertEvent(t.Context(), events.NewEvent{RoomID: roomID, Name: "Once", StartsAt: dbNow.Add(time.Hour), MaximumUsers: 5, CreatedAt: dbNow})
			eventID = id
			return err
		})
		inTx(t, s, func(tx events.Tx) error {
			return tx.InsertParticipation(t.Context(), events.Participation{EventID: eventID, UserID: anna, Role: events.RoleParticipant, JoinedAt: dbNow})
		})
		err := s.InTx(t.Context(), func(tx events.Tx) error {
			return tx.InsertParticipation(t.Context(), events.Participation{EventID: eventID, UserID: anna, Role: events.RoleParticipant, JoinedAt: dbNow})
		})
		if err == nil {
			t.Fatal("a second active participation of Anna was accepted")
		}
	})

	t.Run("the participant list is the creator first, then join time, then user ID, without soft-deleted accounts (REQ-E032, REQ-E067)", func(t *testing.T) {
		t.Parallel()
		first := insertUser(t, pool, 13)
		second := insertUser(t, pool, 14)
		gone := insertUser(t, pool, 15)
		room := seedRoom(t, pool, "Order", creator, first, second, gone)
		var eventID int64
		inTx(t, s, func(tx events.Tx) error {
			id, err := tx.InsertEvent(t.Context(), events.NewEvent{RoomID: room, Name: "Ordered", StartsAt: dbNow.Add(time.Hour), MaximumUsers: 9, CreatedAt: dbNow})
			eventID = id
			return err
		})
		inTx(t, s, func(tx events.Tx) error {
			if err := tx.InsertParticipation(t.Context(), events.Participation{EventID: eventID, UserID: creator, Role: events.RoleCreator, JoinedAt: dbNow}); err != nil {
				return err
			}
			if err := tx.InsertParticipation(t.Context(), events.Participation{EventID: eventID, UserID: second, Role: events.RoleParticipant, JoinedAt: dbNow}); err != nil {
				return err
			}
			if err := tx.InsertParticipation(t.Context(), events.Participation{EventID: eventID, UserID: first, Role: events.RoleParticipant, JoinedAt: dbNow.Add(-time.Minute)}); err != nil {
				return err
			}
			return tx.InsertParticipation(t.Context(), events.Participation{EventID: eventID, UserID: gone, Role: events.RoleParticipant, JoinedAt: dbNow})
		})
		softDeleteUser(t, pool, gone)

		var got []int64
		var seats int
		inTx(t, s, func(tx events.Tx) error {
			parts, err := tx.Participants(t.Context(), eventID)
			for _, p := range parts {
				got = append(got, p.UserID)
			}
			if err != nil {
				return err
			}
			seats, err = tx.Seats(t.Context(), eventID)
			return err
		})
		if want := []int64{creator, first, second}; !reflect.DeepEqual(got, want) {
			t.Fatalf("participants = %v, want %v", got, want)
		}
		if seats != 3 {
			t.Fatalf("seats = %d, want 3 (the soft-deleted account does not count)", seats)
		}
	})

	t.Run("the event list is in time order, then ID, and hides deleted events (REQ-E038, REQ-E040)", func(t *testing.T) {
		t.Parallel()
		room := seedRoom(t, pool, "Lists", creator)
		var late, early, hidden int64
		inTx(t, s, func(tx events.Tx) error {
			var err error
			late, err = tx.InsertEvent(t.Context(), events.NewEvent{RoomID: room, Name: "Late", StartsAt: dbNow.Add(3 * time.Hour), MaximumUsers: 4, CreatedAt: dbNow})
			if err != nil {
				return err
			}
			early, err = tx.InsertEvent(t.Context(), events.NewEvent{RoomID: room, Name: "Early", StartsAt: dbNow.Add(time.Hour), MaximumUsers: 4, CreatedAt: dbNow})
			if err != nil {
				return err
			}
			hidden, err = tx.InsertEvent(t.Context(), events.NewEvent{RoomID: room, Name: "Hidden", StartsAt: dbNow.Add(time.Hour), MaximumUsers: 4, CreatedAt: dbNow})
			return err
		})
		inTx(t, s, func(tx events.Tx) error { return tx.HideEvent(t.Context(), hidden, dbNow) })

		var ids []int64
		inTx(t, s, func(tx events.Tx) error {
			evs, err := tx.Events(t.Context(), room)
			for _, e := range evs {
				ids = append(ids, e.ID)
			}
			return err
		})
		if want := []int64{early, late}; !reflect.DeepEqual(ids, want) {
			t.Fatalf("listed events = %v, want %v", ids, want)
		}
	})

	t.Run("viewerRemoved follows the latest row: a removed latest row gives true, and a rejoin with a new open row gives false (REQ-E021, REQ-E081)", func(t *testing.T) {
		t.Parallel()
		svc := events.NewService(s, func() time.Time { return dbNow }, nil)
		eventID := insertEventRow(t, pool, roomID, "Viewer")
		insertRow(t, pool, eventID, creator, "creator", dbNow, nil, nil)
		removedAt := dbNow.Add(-time.Hour)
		removed := "removed"
		insertRow(t, pool, eventID, anna, "participant", dbNow.Add(-2*time.Hour), &removedAt, &removed)

		page, err := svc.Page(t.Context(), anna, roomID, eventID)
		if err != nil || !page.ViewerRemoved || page.IsParticipant {
			t.Fatalf("Page of the removed Anna = %+v, %v; want viewerRemoved true and no participation", page, err)
		}

		insertRow(t, pool, eventID, anna, "participant", dbNow, nil, nil)
		page, err = svc.Page(t.Context(), anna, roomID, eventID)
		if err != nil || page.ViewerRemoved || !page.IsParticipant {
			t.Fatalf("Page of the rejoined Anna = %+v, %v; want viewerRemoved false and a participation", page, err)
		}
	})
}
