// Package session holds login sessions: the PostgreSQL store, the cookie that
// carries the token, the guards that require a session, and the sweeper that
// removes expired rows.
//
// A session is identified by a random 32-byte token. The browser holds the
// token in a cookie; the table holds only its SHA-256 digest (migration 0005).
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// AbsoluteLifetime ends a session this long after the login that created it (REQ-033).
	AbsoluteLifetime = 30 * 24 * time.Hour
	// IdleTimeout ends a session this long after its last request (REQ-033).
	IdleTimeout = 7 * 24 * time.Hour

	tokenBytes = 32
)

// ErrNoSession is returned for a token that is malformed, unknown, expired,
// ended, or whose user is not active. The caller answers all of them alike.
var ErrNoSession = errors.New("session: no valid session")

// ErrUnknownLogin is returned by CredentialByLogin when no account has the login.
var ErrUnknownLogin = errors.New("session: unknown login")

// ErrCredentialChanged is returned by CreateForLogin when the verified password
// no longer logs the account in.
var ErrCredentialChanged = errors.New("session: credential no longer valid")

// User is the account behind a session, without the password hash.
type User struct {
	ID      int64
	Login   string
	Name    string
	Surname string
	IsAdmin bool
}

// Credential is what a login needs: the account, whether it may log in, and
// the stored password hash.
type Credential struct {
	User         User
	Active       bool
	PasswordHash string
}

// state is what the lookup reads from the session row and its user.
type state struct {
	CreatedAt  time.Time
	LastSeenAt time.Time
	UserActive bool
}

// usable reports whether a session with st may be used at now. Both limits
// are exact: at 30 days after creation, or 7 days after the last use, the
// session has ended.
func usable(st state, now time.Time) bool {
	return st.UserActive &&
		now.Before(st.CreatedAt.Add(AbsoluteLifetime)) &&
		now.Before(st.LastSeenAt.Add(IdleTimeout))
}

// PostgresStore keeps sessions in the sessions table and reads users from the
// users table.
type PostgresStore struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

// NewPostgresStore returns a store that uses pool. now supplies the time for
// every rule, so tests can move it.
func NewPostgresStore(pool *pgxpool.Pool, now func() time.Time) *PostgresStore {
	return &PostgresStore{pool: pool, now: now}
}

const (
	createSQL = `
INSERT INTO sessions (token_hash, user_id, created_at, last_seen_at)
VALUES ($1, $2, $3, $3)`

	// lockCredentialSQL makes a login wait for a reset, password change or
	// delete of the same user, and makes those wait for the login.
	lockCredentialSQL = `SELECT 1 FROM users WHERE id = $1 FOR SHARE`

	// createForLoginSQL must run as its own statement after lockCredentialSQL:
	// only then does its snapshot include what the lock waited for.
	createForLoginSQL = `
INSERT INTO sessions (token_hash, user_id, created_at, last_seen_at)
SELECT $1, u.id, $3, $3
FROM users AS u
WHERE u.id = $2 AND u.status = 'active' AND u.password_hash = $4
  AND NOT EXISTS (SELECT 1 FROM password_resets AS r WHERE r.user_id = u.id)`

	// lockSQL reads the session and its user under a row lock, so a concurrent
	// logout, sweep or user deletion waits for the decision to be recorded.
	lockSQL = `
SELECT u.id, u.login, u.name, u.surname, u.is_admin, u.status = 'active',
       s.created_at, s.last_seen_at
FROM sessions AS s
JOIN users AS u ON u.id = s.user_id
WHERE s.token_hash = $1
FOR UPDATE OF s`

	touchSQL = `UPDATE sessions SET last_seen_at = $2 WHERE token_hash = $1`

	deleteSQL        = `DELETE FROM sessions WHERE token_hash = $1`
	deleteUserSQL    = `DELETE FROM sessions WHERE user_id = $1`
	deleteExpiredSQL = `DELETE FROM sessions WHERE created_at <= $1 OR last_seen_at <= $2`
	// An account with an open admin-started reset is not active for login: the
	// old password stops working until the reset is completed or cancelled
	// (REQ-059). The caller refuses it like a deleted account (REQ-044).
	loginLookupSQL = `SELECT id, login, name, surname, is_admin,
	status = 'active' AND NOT EXISTS (SELECT 1 FROM password_resets WHERE password_resets.user_id = users.id),
	password_hash FROM users WHERE login = $1`
)

// Create starts a session for userID and returns its token. Only the digest
// of the token is stored. It does not check the account; a login uses
// CreateForLogin.
func (s *PostgresStore) Create(ctx context.Context, userID int64) (string, error) {
	token, raw, err := newToken()
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(raw)
	if _, err := s.pool.Exec(ctx, createSQL, digest[:], userID, s.now()); err != nil {
		return "", fmt.Errorf("inserting session: %w", err)
	}
	return token, nil
}

// CreateForLogin is Create for a login that verified a password against
// verifiedHash. It returns ErrCredentialChanged, and stores nothing, unless the
// user is still active, still has that hash and has no open reset (REQ-026,
// REQ-044, REQ-059). The check and the insert are one transaction.
func (s *PostgresStore) CreateForLogin(ctx context.Context, userID int64, verifiedHash string) (string, error) {
	token, raw, err := newToken()
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(raw)

	// Read committed, whatever the server default is: the insert needs a
	// snapshot taken after the lock was granted.
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return "", fmt.Errorf("beginning login session: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if _, err := tx.Exec(ctx, lockCredentialSQL, userID); err != nil {
		return "", fmt.Errorf("locking user %d: %w", userID, err)
	}
	tag, err := tx.Exec(ctx, createForLoginSQL, digest[:], userID, s.now(), verifiedHash)
	if err != nil {
		return "", fmt.Errorf("inserting session: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return "", ErrCredentialChanged
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("committing login session: %w", err)
	}
	return token, nil
}

// Resolve returns the user behind token and moves the session's last use to
// now. A session that is not usable (see usable) returns ErrNoSession and is
// not touched.
func (s *PostgresStore) Resolve(ctx context.Context, token string) (User, error) {
	digest, err := tokenDigest(token)
	if err != nil {
		return User{}, err
	}
	now := s.now()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, fmt.Errorf("beginning session lookup: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var (
		u  User
		st state
	)
	err = tx.QueryRow(ctx, lockSQL, digest).Scan(
		&u.ID, &u.Login, &u.Name, &u.Surname, &u.IsAdmin, &st.UserActive,
		&st.CreatedAt, &st.LastSeenAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, fmt.Errorf("reading session: %w", err)
	}
	if !usable(st, now) {
		return User{}, ErrNoSession
	}
	if _, err := tx.Exec(ctx, touchSQL, digest, now); err != nil {
		return User{}, fmt.Errorf("touching session: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, fmt.Errorf("committing session lookup: %w", err)
	}
	return u, nil
}

// Delete removes the session for token. A malformed token has no row, so it
// is a no-op.
func (s *PostgresStore) Delete(ctx context.Context, token string) error {
	digest, err := tokenDigest(token)
	if err != nil {
		return nil
	}
	if _, err := s.pool.Exec(ctx, deleteSQL, digest); err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}
	return nil
}

// DeleteUserSessions removes every session of userID and reports how many
// rows it removed.
func (s *PostgresStore) DeleteUserSessions(ctx context.Context, userID int64) (int64, error) {
	tag, err := s.pool.Exec(ctx, deleteUserSQL, userID)
	if err != nil {
		return 0, fmt.Errorf("deleting sessions of user %d: %w", userID, err)
	}
	return tag.RowsAffected(), nil
}

// DeleteExpired removes every session that is no longer usable by time alone,
// and reports how many rows it removed. It uses the same boundaries as usable,
// so a row removed here is one that Resolve would refuse.
func (s *PostgresStore) DeleteExpired(ctx context.Context) (int64, error) {
	now := s.now()
	tag, err := s.pool.Exec(ctx, deleteExpiredSQL,
		now.Add(-AbsoluteLifetime), now.Add(-IdleTimeout))
	if err != nil {
		return 0, fmt.Errorf("deleting expired sessions: %w", err)
	}
	return tag.RowsAffected(), nil
}

// CredentialByLogin returns the account with the given login. The column
// collation ignores case and accents, as REQ-011 requires. A deleted account
// is returned with Active false, so the caller refuses it without a
// different answer (REQ-044).
func (s *PostgresStore) CredentialByLogin(ctx context.Context, login string) (Credential, error) {
	var c Credential
	err := s.pool.QueryRow(ctx, loginLookupSQL, login).Scan(
		&c.User.ID, &c.User.Login, &c.User.Name, &c.User.Surname,
		&c.User.IsAdmin, &c.Active, &c.PasswordHash,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Credential{}, ErrUnknownLogin
	}
	if err != nil {
		return Credential{}, fmt.Errorf("reading credential: %w", err)
	}
	return c, nil
}

// newToken returns a new random token, in its base64url text form, and its
// raw bytes.
func newToken() (string, []byte, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("reading random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), raw, nil
}

// tokenDigest returns the SHA-256 digest that the table stores for token. A
// token that is not 32 bytes of unpadded base64url cannot be a session.
func tokenDigest(token string) ([]byte, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != tokenBytes {
		return nil, ErrNoSession
	}
	d := sha256.Sum256(raw)
	return d[:], nil
}
