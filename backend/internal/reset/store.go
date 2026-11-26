package reset

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/account"
)

// PostgresStore keeps resets in password_resets and ends sessions in sessions.
type PostgresStore struct {
	pool *pgxpool.Pool
}

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore returns a store that uses pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

const (
	lockActiveUserSQL = `SELECT id FROM users WHERE id = $1 AND status = 'active' FOR UPDATE`

	upsertResetSQL = `
INSERT INTO password_resets (user_id, token_hash) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, created_at = now()`

	deleteSessionsSQL = `DELETE FROM sessions WHERE user_id = $1`
	deleteResetSQL    = `DELETE FROM password_resets WHERE user_id = $1`

	cancelResetSQL = `DELETE FROM password_resets WHERE user_id = $1`

	// lookupSQL reads the open reset of a digest, but only for an active user.
	lookupSQL = `
SELECT u.id, u.login, u.name, u.surname, u.password_hash
FROM password_resets r
JOIN users u ON u.id = r.user_id
WHERE r.token_hash = $1 AND u.status = 'active'`

	// namesMatchSQL compares with the collation of the name and surname
	// columns, the one their unique constraint uses.
	namesMatchSQL = `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND name = $2 AND surname = $3)`

	lockResetSQL = `SELECT user_id FROM password_resets WHERE token_hash = $1 FOR UPDATE`

	setHashSQL = `UPDATE users SET password_hash = $2 WHERE id = $1 AND status = 'active'`

	lockUserSQL = `SELECT is_admin, status FROM users WHERE id = $1 FOR UPDATE`

	softDeleteSQL = `UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`

	lockAdminSQL = `SELECT id FROM users WHERE is_admin FOR UPDATE`
)

// Start replaces the open reset of the user and ends the user's sessions in one
// transaction. The row lock on the active user keeps a concurrent delete from
// slipping in between.
func (s *PostgresStore) Start(ctx context.Context, userID int64, digest []byte) error {
	return s.inTx(ctx, "starting reset", func(tx pgx.Tx) error {
		if err := lockActive(ctx, tx, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, upsertResetSQL, userID, digest); err != nil {
			return fmt.Errorf("writing reset: %w", err)
		}
		if _, err := tx.Exec(ctx, deleteSessionsSQL, userID); err != nil {
			return fmt.Errorf("ending sessions: %w", err)
		}
		return nil
	})
}

// Cancel removes the open reset of the user.
func (s *PostgresStore) Cancel(ctx context.Context, userID int64) error {
	if _, err := s.pool.Exec(ctx, cancelResetSQL, userID); err != nil {
		return fmt.Errorf("cancelling reset: %w", err)
	}
	return nil
}

// Lookup returns the target of an open reset for an active user.
func (s *PostgresStore) Lookup(ctx context.Context, digest []byte) (Target, error) {
	var t Target
	err := s.pool.QueryRow(ctx, lookupSQL, digest).
		Scan(&t.UserID, &t.Login, &t.Name, &t.Surname, &t.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return Target{}, ErrLinkInvalid
	}
	if err != nil {
		return Target{}, fmt.Errorf("reading reset: %w", err)
	}
	return t, nil
}

// NamesMatch reports whether name and surname equal those of userID under the
// column collation (REQ-010). Pass validated, normalised values.
func (s *PostgresStore) NamesMatch(ctx context.Context, userID int64, name, surname string) (bool, error) {
	var match bool
	if err := s.pool.QueryRow(ctx, namesMatchSQL, userID, name, surname).Scan(&match); err != nil {
		return false, fmt.Errorf("comparing name of user %d: %w", userID, err)
	}
	return match, nil
}

// Finish sets the password and removes the reset and every session of the user,
// in one transaction. The reset row is locked first, so a reset that was
// replaced or cancelled after Lookup cannot complete.
func (s *PostgresStore) Finish(ctx context.Context, digest []byte, userID int64, passwordHash string) error {
	return s.inTx(ctx, "completing reset", func(tx pgx.Tx) error {
		var owner int64
		err := tx.QueryRow(ctx, lockResetSQL, digest).Scan(&owner)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && owner != userID) {
			return ErrLinkInvalid
		}
		if err != nil {
			return fmt.Errorf("locking reset: %w", err)
		}
		tag, err := tx.Exec(ctx, setHashSQL, userID, passwordHash)
		if err != nil {
			return fmt.Errorf("setting password: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return ErrLinkInvalid
		}
		if _, err := tx.Exec(ctx, deleteResetSQL, userID); err != nil {
			return fmt.Errorf("removing reset: %w", err)
		}
		if _, err := tx.Exec(ctx, deleteSessionsSQL, userID); err != nil {
			return fmt.Errorf("ending sessions: %w", err)
		}
		return nil
	})
}

// Delete soft-deletes the user and ends their sessions and open reset, in one
// transaction. The admin row is refused before anything changes.
func (s *PostgresStore) Delete(ctx context.Context, userID int64) (bool, error) {
	changed := false
	err := s.inTx(ctx, "deleting user", func(tx pgx.Tx) error {
		var isAdmin bool
		var status string
		err := tx.QueryRow(ctx, lockUserSQL, userID).Scan(&isAdmin, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return account.ErrUserNotFound
		}
		if err != nil {
			return fmt.Errorf("locking user: %w", err)
		}
		if isAdmin {
			return ErrAdminProtected
		}
		if status == account.StatusDeleted {
			return nil
		}
		if _, err := tx.Exec(ctx, softDeleteSQL, userID); err != nil {
			return fmt.Errorf("soft-deleting user: %w", err)
		}
		if _, err := tx.Exec(ctx, deleteSessionsSQL, userID); err != nil {
			return fmt.Errorf("ending sessions: %w", err)
		}
		if _, err := tx.Exec(ctx, deleteResetSQL, userID); err != nil {
			return fmt.Errorf("removing reset: %w", err)
		}
		changed = true
		return nil
	})
	return changed, err
}

// SetAdminPassword is the write of the admin script's reset (REQ-015). It
// finds the admin account, sets passwordHash, cancels its open reset and ends
// all its sessions, in one transaction. It returns account.ErrNoAdmin when
// there is no admin. The row lock keeps a reset started at the same time from
// surviving the change.
func (s *PostgresStore) SetAdminPassword(ctx context.Context, passwordHash string) error {
	return s.inTx(ctx, "setting the admin password", func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, lockAdminSQL).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return account.ErrNoAdmin
		}
		if err != nil {
			return fmt.Errorf("locking the admin: %w", err)
		}
		if _, err := tx.Exec(ctx, setHashSQL, id, passwordHash); err != nil {
			return fmt.Errorf("setting password: %w", err)
		}
		if _, err := tx.Exec(ctx, deleteResetSQL, id); err != nil {
			return fmt.Errorf("removing reset: %w", err)
		}
		if _, err := tx.Exec(ctx, deleteSessionsSQL, id); err != nil {
			return fmt.Errorf("ending sessions: %w", err)
		}
		return nil
	})
}

// lockActive locks the user row when the user is active. It returns
// account.ErrUserNotFound for an unknown or deleted user.
func lockActive(ctx context.Context, tx pgx.Tx, userID int64) error {
	var id int64
	err := tx.QueryRow(ctx, lockActiveUserSQL, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return account.ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("locking user: %w", err)
	}
	return nil
}

// inTx runs fn in a transaction, committing when fn returns nil. A domain error
// from fn is returned unwrapped so callers can match it.
func (s *PostgresStore) inTx(ctx context.Context, what string, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: beginning transaction: %w", what, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: committing: %w", what, err)
	}
	return nil
}
