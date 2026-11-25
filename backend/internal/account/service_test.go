package account_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/password"
)

// fakeStore records the account it is asked to insert and returns the
// configured result.
type fakeStore struct {
	calls int
	got   account.NewAccount
	user  account.User
	err   error
}

func (f *fakeStore) Insert(_ context.Context, a account.NewAccount) (account.User, error) {
	f.calls++
	f.got = a
	return f.user, f.err
}

const testPassword = "battery-staple-42"

func validRegistration() account.Registration {
	return account.Registration{
		Login:    "alice_01",
		Password: testPassword,
		Name:     "Jose",
		Surname:  "Nunez",
	}
}

func TestRegisterValidationRunsBeforeStore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		edit      func(*account.Registration)
		wantField account.Field
		wantCode  account.Code
	}{
		{
			name:      "login too short",
			edit:      func(r *account.Registration) { r.Login = "abcd" },
			wantField: account.FieldLogin,
			wantCode:  account.CodeLength,
		},
		{
			name:      "login with accent",
			edit:      func(r *account.Registration) { r.Login = "josé12" },
			wantField: account.FieldLogin,
			wantCode:  account.CodeCharacters,
		},
		{
			name:      "login with white space",
			edit:      func(r *account.Registration) { r.Login = "abc de" },
			wantField: account.FieldLogin,
			wantCode:  account.CodeWhitespace,
		},
		{
			name:      "password too short",
			edit:      func(r *account.Registration) { r.Password = "1234567" },
			wantField: account.FieldPassword,
			wantCode:  account.CodeLength,
		},
		{
			name:      "password with white space",
			edit:      func(r *account.Registration) { r.Password = "pass word1" },
			wantField: account.FieldPassword,
			wantCode:  account.CodeWhitespace,
		},
		{
			name:      "name too short",
			edit:      func(r *account.Registration) { r.Name = "J" },
			wantField: account.FieldName,
			wantCode:  account.CodeLength,
		},
		{
			name:      "name with digit",
			edit:      func(r *account.Registration) { r.Name = "Jo3e" },
			wantField: account.FieldName,
			wantCode:  account.CodeCharacters,
		},
		{
			name:      "surname too long",
			edit:      func(r *account.Registration) { r.Surname = strings.Repeat("a", 51) },
			wantField: account.FieldSurname,
			wantCode:  account.CodeLength,
		},
		{
			name:      "surname with digit",
			edit:      func(r *account.Registration) { r.Surname = "Nu1nez" },
			wantField: account.FieldSurname,
			wantCode:  account.CodeCharacters,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &fakeStore{}
			in := validRegistration()
			tt.edit(&in)

			_, err := account.NewService(store).Register(context.Background(), in)

			checkValidation(t, err, tt.wantField, tt.wantCode)
			if store.calls != 0 {
				t.Fatalf("store called %d times for invalid input", store.calls)
			}
		})
	}
}

func TestRegisterStoresOnlyTheHash(t *testing.T) {
	t.Parallel()
	store := &fakeStore{user: account.User{ID: 1}}
	in := validRegistration()

	if _, err := account.NewService(store).Register(context.Background(), in); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if store.calls != 1 {
		t.Fatalf("store calls = %d, want 1", store.calls)
	}
	got := store.got
	if got.Login != in.Login {
		t.Errorf("login = %q, want %q", got.Login, in.Login)
	}
	if strings.Contains(got.PasswordHash, testPassword) {
		t.Fatal("stored hash contains the plain password")
	}
	ok, err := password.Verify(testPassword, got.PasswordHash)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("stored hash does not verify the password")
	}
	wrong, err := password.Verify("another-password-9", got.PasswordHash)
	if err != nil {
		t.Fatalf("Verify wrong password: %v", err)
	}
	if wrong {
		t.Fatal("stored hash verifies a wrong password")
	}
}

func TestRegisterStoresNormalisedNameAndSurname(t *testing.T) {
	t.Parallel()
	store := &fakeStore{user: account.User{ID: 1}}
	in := validRegistration()
	in.Name = "  José  " // NFD accent with padding
	in.Surname = "O’Brien"

	if _, err := account.NewService(store).Register(context.Background(), in); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if store.got.Name != "José" {
		t.Errorf("name = %q, want NFC %q", store.got.Name, "José")
	}
	if store.got.Surname != "O'Brien" {
		t.Errorf("surname = %q, want %q", store.got.Surname, "O'Brien")
	}
}

func TestRegisterReturnsTheStoredUser(t *testing.T) {
	t.Parallel()
	want := account.User{ID: 42, Login: "alice_01", Name: "Jose", Surname: "Nunez"}
	store := &fakeStore{user: want}

	got, err := account.NewService(store).Register(context.Background(), validRegistration())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got != want {
		t.Fatalf("user = %+v, want %+v", got, want)
	}
}

func TestRegisterReportsDuplicates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		storeErr error
		want     error
		other    error
	}{
		{name: "login taken", storeErr: account.ErrLoginTaken, want: account.ErrLoginTaken, other: account.ErrNameTaken},
		{name: "name taken", storeErr: account.ErrNameTaken, want: account.ErrNameTaken, other: account.ErrLoginTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &fakeStore{err: tt.storeErr}

			_, err := account.NewService(store).Register(context.Background(), validRegistration())

			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if errors.Is(err, tt.other) {
				t.Fatalf("error = %v also matches %v", err, tt.other)
			}
		})
	}
}

func TestRegisterUnknownStoreErrorIsNotADuplicate(t *testing.T) {
	t.Parallel()
	boom := errors.New("connection reset by peer")
	store := &fakeStore{err: boom}

	_, err := account.NewService(store).Register(context.Background(), validRegistration())

	if !errors.Is(err, boom) {
		t.Fatalf("error = %v, want the store error", err)
	}
	if errors.Is(err, account.ErrLoginTaken) || errors.Is(err, account.ErrNameTaken) {
		t.Fatalf("unknown store error mapped to a duplicate: %v", err)
	}
	var ve account.ValidationError
	if errors.As(err, &ve) {
		t.Fatalf("unknown store error reported as validation: %v", err)
	}
}
