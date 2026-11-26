package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SQLSTATE for a unique violation, the constraint names from migration 0003
// and the one-admin index from migration 0004.
const (
	sqlUniqueViolation    = "23505"
	constraintLoginKey    = "users_login_key"
	constraintNameKey     = "users_name_surname_key"
	constraintOneAdminKey = "users_one_admin_key"
)

// PostgresStore keeps accounts in the users table.
type PostgresStore struct {
	pool *pgxpool.Pool
}

var (
	_ Store         = (*PostgresStore)(nil)
	_ AdminInserter = (*PostgresStore)(nil)
)

// NewPostgresStore returns a store that uses pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// insertSQL creates an active account. The unique constraints of the table
// decide duplicates, so the check and the insert are one statement.
const insertSQL = `
INSERT INTO users (login, name, surname, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING id, login, name, surname, is_admin`

// Insert creates an active account with the hash from a. A duplicate login
// returns ErrLoginTaken and a duplicate name and surname pair returns
// ErrNameTaken. Any other error is returned wrapped and is not a duplicate.
func (s *PostgresStore) Insert(ctx context.Context, a NewAccount) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, insertSQL, a.Login, a.Name, a.Surname, a.PasswordHash).
		Scan(&u.ID, &u.Login, &u.Name, &u.Surname, &u.IsAdmin)
	if err != nil {
		return User{}, mapInsertError(err)
	}
	return u, nil
}

// insertAdminSQL creates the admin account. The one-admin index refuses a
// second one.
const insertAdminSQL = `
INSERT INTO users (login, name, surname, password_hash, is_admin)
VALUES ($1, $2, $3, $4, true)
RETURNING id, login, name, surname, is_admin`

const adminExistsSQL = `SELECT EXISTS (SELECT 1 FROM users WHERE is_admin)`

// InsertAdmin creates the admin account with the hash from a. A second admin
// returns ErrAdminExists; a duplicate login or name pair, deleted accounts
// included, returns ErrLoginTaken or ErrNameTaken.
func (s *PostgresStore) InsertAdmin(ctx context.Context, a NewAccount) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, insertAdminSQL, a.Login, a.Name, a.Surname, a.PasswordHash).
		Scan(&u.ID, &u.Login, &u.Name, &u.Surname, &u.IsAdmin)
	if err != nil {
		return User{}, mapInsertError(err)
	}
	return u, nil
}

// AdminExists reports whether the admin account is there.
func (s *PostgresStore) AdminExists(ctx context.Context) (bool, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, adminExistsSQL).Scan(&exists); err != nil {
		return false, fmt.Errorf("looking for the admin account: %w", err)
	}
	return exists, nil
}

// mapInsertError turns a unique violation of one of the account rules into
// its sentinel. Every other error is wrapped unchanged.
func mapInsertError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == sqlUniqueViolation {
		switch pgErr.ConstraintName {
		case constraintLoginKey:
			return ErrLoginTaken
		case constraintNameKey:
			return ErrNameTaken
		case constraintOneAdminKey:
			return ErrAdminExists
		}
	}
	return fmt.Errorf("inserting account: %w", err)
}
