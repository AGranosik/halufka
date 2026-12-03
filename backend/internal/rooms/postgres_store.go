package rooms

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SQLSTATE of a unique violation, and the constraint of the one-active-row rule
// (REQ-R077; migration 0009). A join that loses the race for the user's active row gets
// this violation.
const (
	sqlUniqueViolation        = "23505"
	constraintOneActiveMember = "room_memberships_one_active_key"
)

// sqlSerializationFailure is the SQLSTATE of a serialization failure. At REPEATABLE READ,
// a write of a row that a concurrent transaction changed and committed after this
// transaction's snapshot fails with it.
const sqlSerializationFailure = "40001"

// maxRoomTxAttempts is how many times a room leave, removal or delete runs its transaction
// in all, when the transaction fails with a serialization failure. The next attempt takes
// a new snapshot, so it sees the committed change that made the previous attempt fail.
const maxRoomTxAttempts = 3

// PostgresStore is the Store of the room services. It keeps rooms, memberships and
// invitation links in the tables of migrations 0008 to 0010.
type PostgresStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore returns a store that uses pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// InTx runs fn in one REPEATABLE READ transaction, so the reads of one action see one
// snapshot (Store). It commits when fn returns nil. Otherwise it rolls back, and so
// it also does when fn panics (REQ-R056). No row lock is taken for the member cap or
// the room cap (REQ-R057; ANSWER-R73).
func (s *PostgresStore) InTx(ctx context.Context, fn func(tx Tx) error) error {
	raw, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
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

// retryOnSerializationFailure runs attempt, and runs it again while it fails with a
// serialization failure, up to maxRoomTxAttempts times in all. It returns the error of the
// last attempt, and it does not sleep. Each attempt runs the whole action, so a failed
// attempt changes nothing (REQ-R056), and the retry starts from its first read.
func retryOnSerializationFailure(attempt func() error) error {
	var err error
	for range maxRoomTxAttempts {
		err = attempt()
		if !isSerializationFailure(err) {
			return err
		}
	}
	return err
}

// activeMembershipsFrom is the join behind every active membership (section 6): the
// row has no end time, its room is not deleted (REQ-R051) and its account is not
// soft-deleted (REQ-R074). A query adds its own WHERE conditions after it.
const activeMembershipsFrom = `
FROM room_memberships m
JOIN rooms r ON r.id = m.room_id
JOIN users u ON u.id = m.user_id
WHERE m.ended_at IS NULL AND r.deleted_at IS NULL AND u.status = 'active'`

const (
	roomByIDSQL = `
SELECT id, name, creator_user_id, created_at
FROM rooms
WHERE id = $1 AND deleted_at IS NULL`

	activeMembershipSQL = `
SELECT m.role, m.joined_at ` + activeMembershipsFrom + `
  AND m.room_id = $1 AND m.user_id = $2`

	// Creator first, then the oldest join, then the user ID (REQ-R010; the order the
	// member list shows).
	activeMembersSQL = `
SELECT u.id, u.login, u.name, u.surname, m.role ` + activeMembershipsFrom + `
  AND m.room_id = $1
ORDER BY CASE WHEN m.role = 'creator' THEN 0 ELSE 1 END, m.joined_at, m.user_id`

	countActiveMembersSQL = `SELECT count(*) ` + activeMembershipsFrom + `
  AND m.room_id = $1`

	countActiveRoomsSQL = `SELECT count(*) ` + activeMembershipsFrom + `
  AND m.user_id = $1`

	// The member count of each room counts the same rows as countActiveMembersSQL.
	// The order is REQ-R061: name with the halufka_ci_ai collation, then created_at,
	// then the room ID, lowest first.
	listRoomsSQL = `
SELECT r.id, r.name, m.role,
       (SELECT count(*)
        FROM room_memberships m2
        JOIN users u2 ON u2.id = m2.user_id
        WHERE m2.room_id = r.id AND m2.ended_at IS NULL AND u2.status = 'active') AS member_count
` + activeMembershipsFrom + `
  AND m.user_id = $1
ORDER BY r.name COLLATE halufka_ci_ai, r.created_at, r.id`

	activeExpirySQL = `
SELECT i.expires_at
FROM room_invitations i
JOIN rooms r ON r.id = i.room_id
WHERE i.room_id = $1 AND i.revoked_at IS NULL AND i.expires_at > $2 AND r.deleted_at IS NULL`

	insertRoomSQL = `
INSERT INTO rooms (name, creator_user_id, created_at)
VALUES ($1, $2, $3)
RETURNING id, name, creator_user_id, created_at`

	insertMembershipSQL = `
INSERT INTO room_memberships (room_id, user_id, role, joined_at)
VALUES ($1, $2, $3, $4)`

	renameRoomSQL = `UPDATE rooms SET name = $2 WHERE id = $1 AND deleted_at IS NULL`

	setRoomDeletedSQL = `UPDATE rooms SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`

	revokeInvitationsSQL = `
UPDATE room_invitations SET revoked_at = $2
WHERE room_id = $1 AND revoked_at IS NULL`

	endMembershipSQL = `
UPDATE room_memberships SET ended_at = $4, end_reason = $3
WHERE room_id = $1 AND user_id = $2 AND ended_at IS NULL`

	endRoomMembershipsSQL = `
UPDATE room_memberships SET ended_at = $2, end_reason = $3
WHERE room_id = $1 AND ended_at IS NULL`

	insertInvitationSQL = `
INSERT INTO room_invitations (room_id, token_hash, created_at, expires_at)
VALUES ($1, $2, $3, $4)`

	invitationByHashSQL = `
SELECT room_id, created_at, expires_at, revoked_at IS NOT NULL
FROM room_invitations
WHERE token_hash = $1`

	// The latest removal of the user in the room (REQ-R031). A removal always has ended_at.
	removalTimeSQL = `
SELECT ended_at
FROM room_memberships
WHERE room_id = $1 AND user_id = $2 AND end_reason = 'removed'
ORDER BY ended_at DESC
LIMIT 1`
)

// pgTx is the transaction of PostgresStore. It is valid only inside InTx.
type pgTx struct {
	tx pgx.Tx
}

var _ Tx = pgTx{}

func (t pgTx) RoomByID(ctx context.Context, roomID int64) (Room, error) {
	var r Room
	err := t.tx.QueryRow(ctx, roomByIDSQL, roomID).Scan(&r.ID, &r.Name, &r.CreatorUserID, &r.CreatedAt)
	if err != nil {
		return Room{}, readError("reading room", err)
	}
	return r, nil
}

func (t pgTx) ActiveMembership(ctx context.Context, roomID, userID int64) (Membership, error) {
	m := Membership{RoomID: roomID, UserID: userID}
	var role string
	err := t.tx.QueryRow(ctx, activeMembershipSQL, roomID, userID).Scan(&role, &m.JoinedAt)
	if err != nil {
		return Membership{}, readError("reading membership", err)
	}
	m.Role = Role(role)
	return m, nil
}

func (t pgTx) ActiveMembers(ctx context.Context, roomID int64) ([]MemberView, error) {
	rows, err := t.tx.Query(ctx, activeMembersSQL, roomID)
	if err != nil {
		return nil, fmt.Errorf("listing members: %w", err)
	}
	defer rows.Close()
	out := []MemberView{}
	for rows.Next() {
		var m MemberView
		var role string
		if err := rows.Scan(&m.UserID, &m.Login, &m.Name, &m.Surname, &role); err != nil {
			return nil, fmt.Errorf("scanning member: %w", err)
		}
		m.Role = Role(role)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing members: %w", err)
	}
	return out, nil
}

func (t pgTx) CountActiveMembers(ctx context.Context, roomID int64) (int, error) {
	var n int
	if err := t.tx.QueryRow(ctx, countActiveMembersSQL, roomID).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting members: %w", err)
	}
	return n, nil
}

func (t pgTx) CountActiveRooms(ctx context.Context, userID int64) (int, error) {
	var n int
	if err := t.tx.QueryRow(ctx, countActiveRoomsSQL, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting rooms: %w", err)
	}
	return n, nil
}

func (t pgTx) ListRooms(ctx context.Context, userID int64) ([]RoomSummary, error) {
	rows, err := t.tx.Query(ctx, listRoomsSQL, userID)
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	defer rows.Close()
	out := []RoomSummary{}
	for rows.Next() {
		var s RoomSummary
		var role string
		if err := rows.Scan(&s.ID, &s.Name, &role, &s.MemberCount); err != nil {
			return nil, fmt.Errorf("scanning room: %w", err)
		}
		s.Role = Role(role)
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	return out, nil
}

func (t pgTx) ActiveInvitationExpiry(ctx context.Context, roomID int64, now time.Time) (time.Time, error) {
	var expires time.Time
	err := t.tx.QueryRow(ctx, activeExpirySQL, roomID, now).Scan(&expires)
	if err != nil {
		return time.Time{}, readError("reading invitation", err)
	}
	return expires, nil
}

func (t pgTx) InsertRoom(ctx context.Context, in NewRoom) (Room, error) {
	var r Room
	err := t.tx.QueryRow(ctx, insertRoomSQL, in.Name, in.CreatorUserID, in.CreatedAt).
		Scan(&r.ID, &r.Name, &r.CreatorUserID, &r.CreatedAt)
	if err != nil {
		return Room{}, fmt.Errorf("inserting room: %w", err)
	}
	return r, nil
}

// InsertMembership stores a membership row. A second active row of the same user and
// room is the unique violation of constraintOneActiveMember, and it is returned as
// ErrAlreadyActiveMember, so that the join can answer it as no change (REQ-R016).
func (t pgTx) InsertMembership(ctx context.Context, m Membership) error {
	_, err := t.tx.Exec(ctx, insertMembershipSQL, m.RoomID, m.UserID, string(m.Role), m.JoinedAt)
	if isUniqueViolation(err, constraintOneActiveMember) {
		return fmt.Errorf("inserting membership: %w", ErrAlreadyActiveMember)
	}
	if err != nil {
		return fmt.Errorf("inserting membership: %w", err)
	}
	return nil
}

func (t pgTx) RenameRoom(ctx context.Context, roomID int64, name string) error {
	tag, err := t.tx.Exec(ctx, renameRoomSQL, roomID, name)
	return affectedOrNotFound("renaming room", tag, err)
}

func (t pgTx) SetRoomDeleted(ctx context.Context, roomID int64, at time.Time) error {
	tag, err := t.tx.Exec(ctx, setRoomDeletedSQL, roomID, at)
	return affectedOrNotFound("deleting room", tag, err)
}

func (t pgTx) RevokeInvitations(ctx context.Context, roomID int64, at time.Time) error {
	_, err := t.tx.Exec(ctx, revokeInvitationsSQL, roomID, at)
	if err != nil {
		return fmt.Errorf("revoking invitations: %w", err)
	}
	return nil
}

func (t pgTx) EndMembership(ctx context.Context, roomID, userID int64, at time.Time, reason EndReason) error {
	tag, err := t.tx.Exec(ctx, endMembershipSQL, roomID, userID, string(reason), at)
	return affectedOrNotFound("ending membership", tag, err)
}

func (t pgTx) EndRoomMemberships(ctx context.Context, roomID int64, at time.Time, reason EndReason) error {
	_, err := t.tx.Exec(ctx, endRoomMembershipsSQL, roomID, at, string(reason))
	if err != nil {
		return fmt.Errorf("ending room memberships: %w", err)
	}
	return nil
}

// InsertInvitation stores a new unrevoked link. It keeps the digest only (REQ-R049).
// A unique violation of the digest or of the one-unrevoked-link rule is returned as
// an error, and its text carries neither the digest nor the token.
func (t pgTx) InsertInvitation(ctx context.Context, inv Invitation) error {
	if inv.Revoked {
		return errors.New("inserting invitation: the store takes unrevoked links only")
	}
	_, err := t.tx.Exec(ctx, insertInvitationSQL, inv.RoomID, inv.TokenHash[:], inv.CreatedAt, inv.ExpiresAt)
	if err != nil {
		return fmt.Errorf("inserting invitation: %w", err)
	}
	return nil
}

func (t pgTx) InvitationByHash(ctx context.Context, hash [sha256.Size]byte) (Invitation, error) {
	inv := Invitation{TokenHash: hash}
	err := t.tx.QueryRow(ctx, invitationByHashSQL, hash[:]).
		Scan(&inv.RoomID, &inv.CreatedAt, &inv.ExpiresAt, &inv.Revoked)
	if err != nil {
		return Invitation{}, readError("reading invitation", err)
	}
	return inv, nil
}

func (t pgTx) RemovalTime(ctx context.Context, roomID, userID int64) (time.Time, error) {
	var at time.Time
	err := t.tx.QueryRow(ctx, removalTimeSQL, roomID, userID).Scan(&at)
	if err != nil {
		return time.Time{}, readError("reading removal", err)
	}
	return at, nil
}

// isUniqueViolation reports whether err is the unique violation of the named constraint.
func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == sqlUniqueViolation && pgErr.ConstraintName == constraint
}

// isSerializationFailure reports whether err carries the serialization failure SQLSTATE.
func isSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == sqlSerializationFailure
}

// readError maps a query with no row to ErrNotFound and wraps any other error.
func readError(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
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
