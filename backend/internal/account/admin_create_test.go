package account_test

import (
	"context"
	"errors"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/password"
)

type fakeAdminInserter struct {
	calls int
	got   account.NewAccount
	err   error
}

func (f *fakeAdminInserter) InsertAdmin(_ context.Context, a account.NewAccount) (account.User, error) {
	f.calls++
	f.got = a
	if f.err != nil {
		return account.User{}, f.err
	}
	return account.User{ID: 7, Login: a.Login, Name: a.Name, Surname: a.Surname, IsAdmin: true}, nil
}

// CreateAdmin applies the registration rules (REQ-015).
func TestCreateAdmin(t *testing.T) {
	t.Parallel()

	t.Run("normalises the names and hashes the password", func(t *testing.T) {
		t.Parallel()
		store := &fakeAdminInserter{}
		in := validRegistration()
		in.Surname = "  O’Brien "

		user, err := account.CreateAdmin(context.Background(), store, in)
		if err != nil {
			t.Fatalf("CreateAdmin: %v", err)
		}
		if !user.IsAdmin || user.ID != 7 {
			t.Errorf("user = %+v, want the stored admin", user)
		}
		if store.got.Surname != "O'Brien" || store.got.Login != in.Login {
			t.Errorf("stored = %q %q", store.got.Login, store.got.Surname)
		}
		if ok, err := password.Verify(testPassword, store.got.PasswordHash); err != nil || !ok {
			t.Errorf("Verify(stored hash) = %t, %v", ok, err)
		}
	})

	t.Run("validation runs before the store", func(t *testing.T) {
		t.Parallel()
		edits := map[string]func(*account.Registration){
			"login":    func(r *account.Registration) { r.Login = "abcd" },
			"password": func(r *account.Registration) { r.Password = "short" },
			"name":     func(r *account.Registration) { r.Name = "A" },
			"surname":  func(r *account.Registration) { r.Surname = "N1" },
		}
		for field, edit := range edits {
			store := &fakeAdminInserter{}
			in := validRegistration()
			edit(&in)

			_, err := account.CreateAdmin(context.Background(), store, in)

			var verr account.ValidationError
			if !errors.As(err, &verr) || string(verr.Field) != field {
				t.Errorf("%s: error = %v, want a ValidationError for the field", field, err)
			}
			if store.calls != 0 {
				t.Errorf("%s: the store was called", field)
			}
		}
	})

	t.Run("store errors are kept", func(t *testing.T) {
		t.Parallel()
		store := &fakeAdminInserter{err: account.ErrAdminExists}

		_, err := account.CreateAdmin(context.Background(), store, validRegistration())

		if !errors.Is(err, account.ErrAdminExists) {
			t.Fatalf("error = %v, want ErrAdminExists", err)
		}
	})
}
