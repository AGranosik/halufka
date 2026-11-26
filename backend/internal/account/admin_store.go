package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// listUsersSQL reads every account, deleted ones included. It never selects
// password_hash.
const listUsersSQL = `
SELECT id, login, name, surname, status, created_at
FROM users
ORDER BY id`

// getUserSQL reads one account by id, and whether it has an open reset. A row
// in password_resets is an open reset; no column of it is selected.
const getUserSQL = `
SELECT id, login, name, surname, status, created_at,
	EXISTS (SELECT 1 FROM password_resets WHERE password_resets.user_id = users.id)
FROM users
WHERE id = $1`

// ListUsers returns every account. The result is never nil, so an empty list
// is encoded as an empty array.
func (s *PostgresStore) ListUsers(ctx context.Context) ([]AdminUser, error) {
	rows, err := s.pool.Query(ctx, listUsersSQL)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	defer rows.Close()

	users := []AdminUser{}
	for rows.Next() {
		var u AdminUser
		if err := rows.Scan(&u.ID, &u.Login, &u.Name, &u.Surname, &u.Status, &u.RegisteredAt); err != nil {
			return nil, fmt.Errorf("scanning user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reading users: %w", err)
	}
	return users, nil
}

// GetUser returns the account with id, or ErrUserNotFound when there is none.
func (s *PostgresStore) GetUser(ctx context.Context, id int64) (AdminUser, error) {
	var u AdminUser
	err := s.pool.QueryRow(ctx, getUserSQL, id).
		Scan(&u.ID, &u.Login, &u.Name, &u.Surname, &u.Status, &u.RegisteredAt, &u.ResetOpen)
	if errors.Is(err, pgx.ErrNoRows) {
		return AdminUser{}, ErrUserNotFound
	}
	if err != nil {
		return AdminUser{}, fmt.Errorf("getting user: %w", err)
	}
	return u, nil
}
