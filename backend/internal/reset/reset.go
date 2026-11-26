// Package reset holds the admin-started password reset (REQ-021 to REQ-026,
// REQ-046 to REQ-049, REQ-059, REQ-060) and the admin's soft delete of a user
// (REQ-020, REQ-044). Both change the same rows, so they live together.
package reset

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/password"
)

var (
	// ErrLinkInvalid is returned for a token that is unknown, replaced,
	// cancelled, used, or whose user is deleted (REQ-047, REQ-048, REQ-060).
	ErrLinkInvalid = errors.New("reset: link is not valid")
	// ErrIdentityMismatch is returned when login, name or surname do not match
	// the account of the token (REQ-022, REQ-024).
	ErrIdentityMismatch = errors.New("reset: details do not match")
	// ErrSamePassword is returned when the new password is the current one (REQ-023).
	ErrSamePassword = errors.New("reset: new password equals the current password")
	// ErrSelfDelete is returned when an admin deletes their own account (REQ-020).
	ErrSelfDelete = errors.New("reset: an admin cannot delete their own account")
	// ErrAdminProtected is returned when the target of a delete is the admin account.
	ErrAdminProtected = errors.New("reset: the admin account cannot be deleted")
)

// tokenBytes is the size of the random part of a reset link: 256 bits.
const tokenBytes = 32

// Target is the account a token belongs to, as the identity check reads it.
type Target struct {
	UserID       int64
	Login        string
	Name         string
	Surname      string
	PasswordHash string
}

// Store is what the Service needs from persistence. Postgres is implemented by
// PostgresStore. Every method that changes more than one row runs in one
// transaction.
type Store interface {
	// Start replaces any open reset of the user with the one for digest and
	// ends the user's sessions (REQ-026, REQ-048). It returns account.ErrUserNotFound
	// for an unknown or deleted user.
	Start(ctx context.Context, userID int64, digest []byte) error
	// Cancel removes the open reset of the user, if any (REQ-047).
	Cancel(ctx context.Context, userID int64) error
	// Lookup returns the target of an open reset for digest, or ErrLinkInvalid.
	Lookup(ctx context.Context, digest []byte) (Target, error)
	// NamesMatch reports whether name and surname are the pair of userID, as
	// the uniqueness rule of registration compares them (REQ-010).
	NamesMatch(ctx context.Context, userID int64, name, surname string) (bool, error)
	// Finish sets the password of userID, removes the open reset and ends every
	// session of the user (REQ-026). It returns ErrLinkInvalid when the reset
	// for digest is no longer open for userID.
	Finish(ctx context.Context, digest []byte, userID int64, passwordHash string) error
	// Delete soft-deletes the user, ends their sessions and removes their open
	// reset (REQ-020, REQ-044, REQ-060). It reports whether the row changed; a
	// user already deleted is not an error (REQ-045). It returns
	// account.ErrUserNotFound for an unknown id and ErrAdminProtected for the admin.
	Delete(ctx context.Context, userID int64) (changed bool, err error)
}

// Service runs the reset and delete rules over a Store.
type Service struct {
	store Store
}

// NewService returns a Service that uses store.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// StartReset opens a reset for the user and returns its token. The token is
// shown once to the admin; only its digest is stored.
func (s *Service) StartReset(ctx context.Context, userID int64) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", fmt.Errorf("reset: creating token: %w", err)
	}
	if err := s.store.Start(ctx, userID, digest(token)); err != nil {
		return "", err
	}
	return token, nil
}

// CancelReset removes the open reset of the user (REQ-047). Cancelling when no
// reset is open is not an error.
func (s *Service) CancelReset(ctx context.Context, userID int64) error {
	return s.store.Cancel(ctx, userID)
}

// Check confirms the token and the identity before the new-password step
// (REQ-022). It changes nothing.
func (s *Service) Check(ctx context.Context, token, login, name, surname string) error {
	_, err := s.target(ctx, token, login, name, surname)
	return err
}

// Complete sets the new password after the identity check (REQ-023). The
// password follows the rules of REQ-008 and REQ-009 and must differ from the
// current one. On success the reset is gone and every session of the user has
// ended (REQ-026, REQ-050).
func (s *Service) Complete(ctx context.Context, token, login, name, surname, newPassword string) error {
	t, err := s.target(ctx, token, login, name, surname)
	if err != nil {
		return err
	}
	if err := account.ValidatePassword(newPassword); err != nil {
		return err
	}
	same, err := password.Verify(newPassword, t.PasswordHash)
	if err != nil {
		return fmt.Errorf("reset: comparing with the current password: %w", err)
	}
	if same {
		return ErrSamePassword
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("reset: hashing the new password: %w", err)
	}
	return s.store.Finish(ctx, digest(token), t.UserID, hash)
}

// DeleteUser soft-deletes target on behalf of actor. An admin cannot delete
// their own account (REQ-020). changed is false when the user was already deleted.
func (s *Service) DeleteUser(ctx context.Context, actorID, targetID int64) (changed bool, err error) {
	if actorID == targetID {
		return false, ErrSelfDelete
	}
	return s.store.Delete(ctx, targetID)
}

// target looks up the token and compares the identity the visitor typed with
// the account. Login is compared with account.ComparisonKey (REQ-011); name and
// surname are validated and then compared by the store (REQ-010). Input that
// fails validation cannot match any account, so it is ErrIdentityMismatch.
func (s *Service) target(ctx context.Context, token, login, name, surname string) (Target, error) {
	if token == "" {
		return Target{}, ErrLinkInvalid
	}
	t, err := s.store.Lookup(ctx, digest(token))
	if err != nil {
		return Target{}, err
	}
	if account.ValidateLogin(login) != nil {
		return Target{}, ErrIdentityMismatch
	}
	nameIn, err := account.ValidateName(name)
	if err != nil {
		return Target{}, ErrIdentityMismatch
	}
	surnameIn, err := account.ValidateSurname(surname)
	if err != nil {
		return Target{}, ErrIdentityMismatch
	}
	if account.ComparisonKey(strings.TrimSpace(login)) != account.ComparisonKey(t.Login) {
		return Target{}, ErrIdentityMismatch
	}
	pairOK, err := s.store.NamesMatch(ctx, t.UserID, nameIn, surnameIn)
	if err != nil {
		return Target{}, fmt.Errorf("reset: comparing the name: %w", err)
	}
	if !pairOK {
		return Target{}, ErrIdentityMismatch
	}
	return t, nil
}

// newToken returns 256 random bits in base64url text, which is what the link
// carries after '#'.
func newToken() (string, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// digest is the SHA-256 of the token text. The table keeps only this digest.
func digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
