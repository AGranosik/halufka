package reset_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/reset"
)

const (
	currentPassword = "current-pass-1"
	newPassword     = "fresh-pass-2"
)

// fakeStore is an in-memory reset.Store. It keeps one open reset per user.
type fakeStore struct {
	t            *testing.T
	target       reset.Target
	lookupErr    error
	openDigest   []byte
	finishCalled bool
	finishHash   string
	deleteCalls  int
}

func (f *fakeStore) Start(_ context.Context, _ int64, digest []byte) error {
	f.openDigest = digest
	return nil
}

func (f *fakeStore) Cancel(_ context.Context, _ int64) error {
	f.openDigest = nil
	return nil
}

func (f *fakeStore) Lookup(_ context.Context, digest []byte) (reset.Target, error) {
	if f.lookupErr != nil {
		return reset.Target{}, f.lookupErr
	}
	if !bytes.Equal(digest, f.openDigest) {
		return reset.Target{}, reset.ErrLinkInvalid
	}
	return f.target, nil
}

func (f *fakeStore) NamesMatch(_ context.Context, _ int64, name, surname string) (bool, error) {
	return account.PairKey(name, surname) == account.PairKey(f.target.Name, f.target.Surname), nil
}

func (f *fakeStore) Finish(_ context.Context, _ []byte, _ int64, passwordHash string) error {
	f.finishCalled = true
	f.finishHash = passwordHash
	return nil
}

func (f *fakeStore) Delete(_ context.Context, _ int64) (bool, error) {
	f.deleteCalls++
	return true, nil
}

// newTarget returns an active account with the current password hashed.
func newTarget(t *testing.T) reset.Target {
	t.Helper()
	hash, err := password.Hash(currentPassword)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	// The store holds names in their normalised form (U+2019 is stored as U+0027).
	return reset.Target{UserID: 7, Login: "anna_k", Name: "José", Surname: "O'Neil", PasswordHash: hash}
}

// startedService returns a service whose store has one open reset, and the token.
func startedService(t *testing.T) (*reset.Service, *fakeStore, string) {
	t.Helper()
	store := &fakeStore{t: t, target: newTarget(t)}
	svc := reset.NewService(store)
	token, err := svc.StartReset(context.Background(), 7)
	if err != nil {
		t.Fatalf("StartReset: %v", err)
	}
	return svc, store, token
}

func TestStartResetStoresOnlyTheDigest(t *testing.T) {
	t.Parallel()
	_, store, token := startedService(t)

	if len(token) < 40 {
		t.Errorf("token %q is too short for 256 random bits", token)
	}
	sum := sha256.Sum256([]byte(token))
	if !bytes.Equal(store.openDigest, sum[:]) {
		t.Errorf("stored value is not the SHA-256 of the token")
	}
	if bytes.Contains(store.openDigest, []byte(token)) {
		t.Errorf("the token itself reached the store")
	}
}

func TestStartResetsGiveDifferentTokens(t *testing.T) {
	t.Parallel()
	svc := reset.NewService(&fakeStore{t: t, target: newTarget(t)})
	a, err := svc.StartReset(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.StartReset(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("two resets gave the same token")
	}
}

func TestCheckRefusesAnEmptyOrUnknownToken(t *testing.T) {
	t.Parallel()
	svc, _, _ := startedService(t)
	ctx := context.Background()

	if err := svc.Check(ctx, "", "anna_k", "Jose", "Nunez"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("empty token: %v, want ErrLinkInvalid", err)
	}
	if err := svc.Check(ctx, "not-a-token", "anna_k", "Jose", "Nunez"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("unknown token: %v, want ErrLinkInvalid", err)
	}
}

func TestCheckIdentityIsCaseAndAccentInsensitive(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, login, first, last string
	}{
		{name: "login in upper case", login: "ANNA_K", first: "José", last: "O'Neil"},
		{name: "name without accent", login: "anna_k", first: "Jose", last: "O'Neil"},
		{name: "name in upper case", login: "anna_k", first: "JOSÉ", last: "o'neil"},
		{name: "typographic apostrophe in the surname", login: "anna_k", first: "José", last: "O’Neil"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc, _, token := startedService(t)
			if err := svc.Check(context.Background(), token, tt.login, tt.first, tt.last); err != nil {
				t.Errorf("Check: %v, want nil", err)
			}
		})
	}
}

func TestCheckRefusesAWrongDetail(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, login, first, last string
	}{
		{name: "wrong login", login: "anna_x", first: "José", last: "O'Neil"},
		{name: "wrong name", login: "anna_k", first: "Maria", last: "O'Neil"},
		{name: "wrong surname", login: "anna_k", first: "José", last: "Nunez"},
		{name: "login with a space", login: "anna k", first: "José", last: "O'Neil"},
		{name: "name that fails validation", login: "anna_k", first: "J", last: "O'Neil"},
		{name: "name with an inner tab", login: "anna_k", first: "Jo\tse", last: "O'Neil"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc, _, token := startedService(t)
			err := svc.Check(context.Background(), token, tt.login, tt.first, tt.last)
			if !errors.Is(err, reset.ErrIdentityMismatch) {
				t.Errorf("Check: %v, want ErrIdentityMismatch", err)
			}
		})
	}
}

func TestCompleteSetsANewPasswordHash(t *testing.T) {
	t.Parallel()
	svc, store, token := startedService(t)

	if err := svc.Complete(context.Background(), token, "anna_k", "José", "O'Neil", newPassword); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if !store.finishCalled {
		t.Fatal("Finish was not called")
	}
	ok, err := password.Verify(newPassword, store.finishHash)
	if err != nil || !ok {
		t.Errorf("stored hash does not verify the new password: ok=%v err=%v", ok, err)
	}
}

func TestCompleteRefusesTheCurrentPassword(t *testing.T) {
	t.Parallel()
	svc, store, token := startedService(t)

	err := svc.Complete(context.Background(), token, "anna_k", "José", "O'Neil", currentPassword)
	if !errors.Is(err, reset.ErrSamePassword) {
		t.Fatalf("Complete with the current password: %v, want ErrSamePassword", err)
	}
	if store.finishCalled {
		t.Error("Finish ran for a refused password")
	}
}

func TestCompleteRefusesAPasswordThatBreaksTheRules(t *testing.T) {
	t.Parallel()
	svc, store, token := startedService(t)

	err := svc.Complete(context.Background(), token, "anna_k", "José", "O'Neil", "short")
	var verr account.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("Complete with a short password: %v, want a ValidationError", err)
	}
	if store.finishCalled {
		t.Error("Finish ran for an invalid password")
	}
}

func TestCompleteChecksTheIdentityAgain(t *testing.T) {
	t.Parallel()
	svc, store, token := startedService(t)

	err := svc.Complete(context.Background(), token, "anna_k", "Maria", "O'Neil", newPassword)
	if !errors.Is(err, reset.ErrIdentityMismatch) {
		t.Fatalf("Complete with a wrong name: %v, want ErrIdentityMismatch", err)
	}
	if store.finishCalled {
		t.Error("Finish ran after a failed identity check")
	}
}

func TestDeleteUserRefusesTheAdminsOwnAccount(t *testing.T) {
	t.Parallel()
	store := &fakeStore{t: t}
	svc := reset.NewService(store)

	changed, err := svc.DeleteUser(context.Background(), 5, 5)
	if !errors.Is(err, reset.ErrSelfDelete) {
		t.Fatalf("DeleteUser(self): %v, want ErrSelfDelete", err)
	}
	if changed {
		t.Error("changed = true for a refused delete")
	}
	if store.deleteCalls != 0 {
		t.Error("the store was asked to delete a refused self-delete")
	}
}

func TestDeleteUserPassesOtherUsersToTheStore(t *testing.T) {
	t.Parallel()
	store := &fakeStore{t: t}
	svc := reset.NewService(store)

	changed, err := svc.DeleteUser(context.Background(), 5, 9)
	if err != nil || !changed {
		t.Fatalf("DeleteUser: changed=%v err=%v, want true and nil", changed, err)
	}
	if store.deleteCalls != 1 {
		t.Errorf("store Delete calls = %d, want 1", store.deleteCalls)
	}
}
