package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/AGranosik/halufka/backend/internal/password"
)

// ErrLoginTaken is returned when the login belongs to an account, active or
// deleted (REQ-005, REQ-035).
var ErrLoginTaken = errors.New("account: login is already taken")

// ErrNameTaken is returned when the name and surname pair belongs to an
// account, active or deleted (REQ-004, REQ-035).
var ErrNameTaken = errors.New("account: name and surname are already registered")

// Registration is the input of a new account as the visitor typed it. The
// password is plain text here; it is hashed before it reaches the store.
type Registration struct {
	Login    string
	Password string
	Name     string
	Surname  string
}

// User is the public summary of an account. It never carries the password hash.
type User struct {
	ID      int64
	Login   string
	Name    string
	Surname string
	IsAdmin bool
}

// NewAccount is what the store writes: validated fields and the hashed password.
type NewAccount struct {
	Login        string
	Name         string
	Surname      string
	PasswordHash string
}

// Store is what the Service needs from persistence. PostgresStore implements it.
type Store interface {
	// Insert creates an active account and returns it. A unique rule that
	// refuses the row is reported as ErrLoginTaken or ErrNameTaken.
	Insert(ctx context.Context, a NewAccount) (User, error)
}

// Service validates registrations and creates accounts.
type Service struct {
	store Store
}

// NewService returns a Service that writes accounts to store.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Register validates in, hashes the password and stores the new account. The
// store is not called when validation fails. A validation failure is returned
// as a ValidationError; a duplicate as ErrLoginTaken or ErrNameTaken.
func (s *Service) Register(ctx context.Context, in Registration) (User, error) {
	a, err := prepare(in)
	if err != nil {
		return User{}, fmt.Errorf("registration: %w", err)
	}
	user, err := s.store.Insert(ctx, a)
	if err != nil {
		return User{}, fmt.Errorf("storing account: %w", err)
	}
	return user, nil
}

// prepare applies the account rules to in and returns what a store writes:
// the normalised names and the hash of the password. Registration and the
// admin script share it, so their rules cannot drift apart.
func prepare(in Registration) (NewAccount, error) {
	if err := ValidateLogin(in.Login); err != nil {
		return NewAccount{}, err
	}
	if err := ValidatePassword(in.Password); err != nil {
		return NewAccount{}, err
	}
	name, err := ValidateName(in.Name)
	if err != nil {
		return NewAccount{}, err
	}
	surname, err := ValidateSurname(in.Surname)
	if err != nil {
		return NewAccount{}, err
	}
	hash, err := password.Hash(in.Password)
	if err != nil {
		return NewAccount{}, fmt.Errorf("hashing password: %w", err)
	}
	return NewAccount{Login: in.Login, Name: name, Surname: surname, PasswordHash: hash}, nil
}
