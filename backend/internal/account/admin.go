package account

import (
	"context"
	"errors"
	"time"
)

// ErrUserNotFound is returned when no account has the requested id.
var ErrUserNotFound = errors.New("account: user not found")

// Status values of an account (REQ-042).
const (
	StatusActive  = "active"
	StatusDeleted = "deleted"
)

// AdminUser is the admin's view of an account: the summary and the registration
// time. It never carries the password hash (REQ-043).
type AdminUser struct {
	ID           int64
	Login        string
	Name         string
	Surname      string
	Status       string
	RegisteredAt time.Time
}

// AdminReader reads accounts for the admin panel, deleted accounts included
// (REQ-042). PostgresStore implements it.
type AdminReader interface {
	// ListUsers returns every account. The order is not specified.
	ListUsers(ctx context.Context) ([]AdminUser, error)
	// GetUser returns the account with id, or ErrUserNotFound.
	GetUser(ctx context.Context, id int64) (AdminUser, error)
}
