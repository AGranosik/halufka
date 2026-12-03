package events

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is the Store of the event services. It keeps events and participations
// in the tables of migrations 0011 and 0012, and reads rooms and accounts in the tables
// of the rooms and auth features.
type PostgresStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore returns a store that uses pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// InTx runs fn in one READ COMMITTED transaction (Store). It commits when fn returns nil.
// Otherwise it rolls back, and so it also does when fn panics (REQ-E074).
func (s *PostgresStore) InTx(ctx context.Context, fn func(tx Tx) error) error {
	raw, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	// After a successful Commit, Rollback returns pgx.ErrTxClosed. That is expected.
	defer func() { _ = raw.Rollback(ctx) }()
	if err := fn(pgTx{tx: raw}); err != nil {
		return err
	}
	if err := raw.Commit(ctx); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}
	return nil
}

// countedCond is the condition of a counted participation (REQ-E081) on the aliases p (the
// participation row) and e (its event row). It is the one definition that every count, list,
// check and write of the store uses. A participation is counted only when all of these hold:
//   - the row is open, ended_at is null (REQ-E081 (a));
//   - the user has an active room membership in the event's room: the membership is open, the
//     room is not deleted, and the account is not soft-deleted (REQ-E081 (b) to (d); rooms
//     section 6);
//   - the row was joined no earlier than that membership (REQ-E081 (e)).
//
// A row of a former member, or one made before the user rejoined, is therefore not counted.
const countedCond = `p.ended_at IS NULL AND EXISTS (
    SELECT 1
    FROM room_memberships cm
    JOIN rooms cr ON cr.id = cm.room_id
    JOIN users cu ON cu.id = cm.user_id
    WHERE cm.room_id = e.room_id AND cm.user_id = p.user_id
      AND cm.ended_at IS NULL AND cr.deleted_at IS NULL AND cu.status = 'active'
      AND p.joined_at >= cm.joined_at)`

// The SQL of the store. A live event has no deleted_at (REQ-E064). Every count and list of
// participations uses countedCond (REQ-E081).
const (
	// activeMemberSQL takes a share lock on the membership row. A room change that ends the
	// membership needs the lock to write, so a create or a join cannot race it (REQ-E080).
	activeMemberSQL = `
SELECT 1
FROM room_memberships m
JOIN rooms r ON r.id = m.room_id
JOIN users u ON u.id = m.user_id
WHERE m.room_id = $1 AND m.user_id = $2
  AND m.ended_at IS NULL AND r.deleted_at IS NULL AND u.status = 'active'
FOR SHARE OF m`

	eventSQL = `
SELECT e.id, e.room_id, e.name, e.starts_at, e.maximum_users,
       (SELECT count(*)
        FROM event_participations p
        WHERE p.event_id = e.id AND ` + countedCond + `)
FROM events e
WHERE e.id = $2 AND e.room_id = $1 AND e.deleted_at IS NULL`

	// lockEventSQL takes the event row lock (REQ-E080). The seat count is read separately.
	lockEventSQL = `
SELECT id, room_id, name, starts_at, maximum_users
FROM events
WHERE id = $2 AND room_id = $1 AND deleted_at IS NULL
FOR UPDATE`

	countedParticipationSQL = `
SELECT p.role, p.joined_at
FROM event_participations p
JOIN events e ON e.id = p.event_id
WHERE p.event_id = $1 AND p.user_id = $2 AND ` + countedCond

	removedSQL = `
SELECT EXISTS (
    SELECT 1 FROM event_participations
    WHERE event_id = $1 AND user_id = $2 AND end_reason = 'removed')`

	// latestEndReasonSQL reads the row with the latest joined_at; a tie goes to the later row ID.
	latestEndReasonSQL = `
SELECT COALESCE(p.end_reason, '')
FROM event_participations p
WHERE p.event_id = $1 AND p.user_id = $2
ORDER BY p.joined_at DESC, p.id DESC
LIMIT 1`

	seatsSQL = `
SELECT count(*)
FROM event_participations p
JOIN events e ON e.id = p.event_id
WHERE p.event_id = $1 AND ` + countedCond

	// participantsSQL is the order of REQ-E067: the creator first, then the join time,
	// then the user ID, lowest first (OQ-E71 (i)).
	participantsSQL = `
SELECT u.id, u.login, u.name, u.surname, p.role
FROM event_participations p
JOIN events e ON e.id = p.event_id
JOIN users u ON u.id = p.user_id
WHERE p.event_id = $1 AND ` + countedCond + `
ORDER BY CASE WHEN p.role = 'creator' THEN 0 ELSE 1 END, p.joined_at, u.id`

	// eventsOfRoomSQL is the order of REQ-E040: time, then ID. Deleted events are hidden (REQ-E038).
	eventsOfRoomSQL = `
SELECT e.id, e.room_id, e.name, e.starts_at, e.maximum_users,
       (SELECT count(*)
        FROM event_participations p
        WHERE p.event_id = e.id AND ` + countedCond + `)
FROM events e
WHERE e.room_id = $1 AND e.deleted_at IS NULL
ORDER BY e.starts_at, e.id`

	insertEventSQL = `
INSERT INTO events (room_id, name, starts_at, maximum_users, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`

	insertParticipationSQL = `
INSERT INTO event_participations (event_id, user_id, role, joined_at)
VALUES ($1, $2, $3, $4)`

	updateEventSQL = `
UPDATE events SET name = $2, starts_at = $3, maximum_users = $4
WHERE id = $1 AND deleted_at IS NULL`

	// endParticipationSQL ends the counted participation (REQ-E024, REQ-E026).
	endParticipationSQL = `
UPDATE event_participations p SET ended_at = $4, end_reason = $3
FROM events e
WHERE e.id = p.event_id AND p.event_id = $1 AND p.user_id = $2 AND ` + countedCond

	// endUncountedParticipationSQL closes the open row of a user that is not counted, of an
	// account that is not soft-deleted (REQ-E082, REQ-E032).
	endUncountedParticipationSQL = `
UPDATE event_participations p SET ended_at = $4, end_reason = $3
FROM events e, users u
WHERE e.id = p.event_id AND p.event_id = $1 AND p.user_id = $2
  AND p.ended_at IS NULL
  AND u.id = p.user_id AND u.status = 'active'
  AND NOT (` + countedCond + `)`

	// endOpenParticipationsSQL ends every open row of the event, of accounts that are not
	// soft-deleted (REQ-E038). Soft-deleted accounts keep their rows (REQ-E032).
	endOpenParticipationsSQL = `
UPDATE event_participations p SET ended_at = $2, end_reason = $3
FROM users u
WHERE p.event_id = $1 AND p.ended_at IS NULL
  AND u.id = p.user_id AND u.status = 'active'`

	hideEventSQL = `
UPDATE events SET deleted_at = $2
WHERE id = $1 AND deleted_at IS NULL`
)

// pgTx is the transaction of PostgresStore. It is valid only inside InTx.
type pgTx struct {
	tx pgx.Tx
}

var _ Tx = pgTx{}

func (t pgTx) ActiveMember(ctx context.Context, roomID, userID int64) error {
	var one int
	err := t.tx.QueryRow(ctx, activeMemberSQL, roomID, userID).Scan(&one)
	return readError("reading membership", err)
}

func (t pgTx) Event(ctx context.Context, roomID, eventID int64) (Event, error) {
	var e Event
	err := t.tx.QueryRow(ctx, eventSQL, roomID, eventID).
		Scan(&e.ID, &e.RoomID, &e.Name, &e.StartsAt, &e.MaximumUsers, &e.ParticipantCount)
	if err != nil {
		return Event{}, readError("reading event", err)
	}
	e.StartsAt = e.StartsAt.UTC()
	return e, nil
}

func (t pgTx) LockEvent(ctx context.Context, roomID, eventID int64) (Event, error) {
	var e Event
	err := t.tx.QueryRow(ctx, lockEventSQL, roomID, eventID).
		Scan(&e.ID, &e.RoomID, &e.Name, &e.StartsAt, &e.MaximumUsers)
	if err != nil {
		return Event{}, readError("locking event", err)
	}
	e.StartsAt = e.StartsAt.UTC()
	return e, nil
}

func (t pgTx) CountedParticipation(ctx context.Context, eventID, userID int64) (Participation, error) {
	p := Participation{EventID: eventID, UserID: userID}
	var role string
	err := t.tx.QueryRow(ctx, countedParticipationSQL, eventID, userID).Scan(&role, &p.JoinedAt)
	if err != nil {
		return Participation{}, readError("reading participation", err)
	}
	p.Role = Role(role)
	p.JoinedAt = p.JoinedAt.UTC()
	return p, nil
}

func (t pgTx) Removed(ctx context.Context, eventID, userID int64) (bool, error) {
	var removed bool
	if err := t.tx.QueryRow(ctx, removedSQL, eventID, userID).Scan(&removed); err != nil {
		return false, fmt.Errorf("reading removal: %w", err)
	}
	return removed, nil
}

func (t pgTx) LatestEndReason(ctx context.Context, eventID, userID int64) (EndReason, error) {
	var reason string
	err := t.tx.QueryRow(ctx, latestEndReasonSQL, eventID, userID).Scan(&reason)
	if err != nil {
		return "", readError("reading latest participation", err)
	}
	return EndReason(reason), nil
}

func (t pgTx) Seats(ctx context.Context, eventID int64) (int, error) {
	var n int
	if err := t.tx.QueryRow(ctx, seatsSQL, eventID).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting seats: %w", err)
	}
	return n, nil
}

func (t pgTx) Participants(ctx context.Context, eventID int64) ([]Participant, error) {
	rows, err := t.tx.Query(ctx, participantsSQL, eventID)
	if err != nil {
		return nil, fmt.Errorf("listing participants: %w", err)
	}
	defer rows.Close()
	out := []Participant{}
	for rows.Next() {
		var p Participant
		var role string
		if err := rows.Scan(&p.UserID, &p.Login, &p.Name, &p.Surname, &role); err != nil {
			return nil, fmt.Errorf("scanning participant: %w", err)
		}
		p.Role = Role(role)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing participants: %w", err)
	}
	return out, nil
}

func (t pgTx) Events(ctx context.Context, roomID int64) ([]Event, error) {
	rows, err := t.tx.Query(ctx, eventsOfRoomSQL, roomID)
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.RoomID, &e.Name, &e.StartsAt, &e.MaximumUsers, &e.ParticipantCount); err != nil {
			return nil, fmt.Errorf("scanning event: %w", err)
		}
		e.StartsAt = e.StartsAt.UTC()
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	return out, nil
}

func (t pgTx) InsertEvent(ctx context.Context, in NewEvent) (int64, error) {
	var id int64
	err := t.tx.QueryRow(ctx, insertEventSQL, in.RoomID, in.Name, in.StartsAt, in.MaximumUsers, in.CreatedAt).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("inserting event: %w", err)
	}
	return id, nil
}

func (t pgTx) InsertParticipation(ctx context.Context, p Participation) error {
	_, err := t.tx.Exec(ctx, insertParticipationSQL, p.EventID, p.UserID, string(p.Role), p.JoinedAt)
	if err != nil {
		return fmt.Errorf("inserting participation: %w", err)
	}
	return nil
}

func (t pgTx) UpdateEvent(ctx context.Context, e Event) error {
	tag, err := t.tx.Exec(ctx, updateEventSQL, e.ID, e.Name, e.StartsAt, e.MaximumUsers)
	return affectedOrNotFound("updating event", tag, err)
}

func (t pgTx) EndParticipation(ctx context.Context, eventID, userID int64, at time.Time, reason EndReason) error {
	tag, err := t.tx.Exec(ctx, endParticipationSQL, eventID, userID, string(reason), at)
	return affectedOrNotFound("ending participation", tag, err)
}

func (t pgTx) EndUncountedParticipation(ctx context.Context, eventID, userID int64, at time.Time, reason EndReason) error {
	if _, err := t.tx.Exec(ctx, endUncountedParticipationSQL, eventID, userID, string(reason), at); err != nil {
		return fmt.Errorf("ending uncounted participation: %w", err)
	}
	return nil
}

func (t pgTx) EndOpenParticipations(ctx context.Context, eventID int64, at time.Time, reason EndReason) error {
	if _, err := t.tx.Exec(ctx, endOpenParticipationsSQL, eventID, at, string(reason)); err != nil {
		return fmt.Errorf("ending participations: %w", err)
	}
	return nil
}

func (t pgTx) HideEvent(ctx context.Context, eventID int64, at time.Time) error {
	tag, err := t.tx.Exec(ctx, hideEventSQL, eventID, at)
	return affectedOrNotFound("hiding event", tag, err)
}

// readError maps the result of a query to the store's errors: a query with no row is
// ErrNotFound, any other error is wrapped with op, and a nil err stays nil.
func readError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// affectedOrNotFound returns the error of a write, or ErrNotFound when no row matched.
func affectedOrNotFound(op string, tag pgconn.CommandTag, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
