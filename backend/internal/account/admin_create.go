package account

import (
	"context"
	"errors"
	"fmt"
)

var (
	// ErrAdminExists is returned when an admin account is already there. There
	// is only one (REQ-015).
	ErrAdminExists = errors.New("account: an admin account already exists")
	// ErrNoAdmin is returned when an operation needs the admin account and
	// there is none.
	ErrNoAdmin = errors.New("account: there is no admin account")
)

// AdminInserter writes the admin account. PostgresStore implements it.
type AdminInserter interface {
	// InsertAdmin creates the active admin account and returns it. It reports
	// ErrAdminExists, ErrLoginTaken or ErrNameTaken when a unique rule refuses
	// the row.
	InsertAdmin(ctx context.Context, a NewAccount) (User, error)
}

// CreateAdmin validates in by the registration rules, hashes the password and
// stores the admin account (REQ-015, REQ-040). The store is not called when
// validation fails.
func CreateAdmin(ctx context.Context, store AdminInserter, in Registration) (User, error) {
	a, err := prepare(in)
	if err != nil {
		return User{}, fmt.Errorf("creating admin: %w", err)
	}
	user, err := store.InsertAdmin(ctx, a)
	if err != nil {
		return User{}, fmt.Errorf("storing admin account: %w", err)
	}
	return user, nil
}
