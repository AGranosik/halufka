package adminscript_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/adminscript"
	"github.com/AGranosik/halufka/backend/internal/password"
)

const (
	secretPassword = "Sup3r-secret-pass"

	labelName        = "Name: "
	labelSurname     = "Surname: "
	labelLogin       = "Login: "
	labelPassword    = "Password: "
	labelNewPassword = "New password: "
)

var errBoom = errors.New("boom")

// fakePrompter answers prompts from a list and records what was asked.
type fakePrompter struct {
	answers []string
	asked   []string // labels in order
	secret  []string // labels asked with hidden input
	err     error
}

func (f *fakePrompter) next(label string) (string, error) {
	f.asked = append(f.asked, label)
	if f.err != nil {
		return "", f.err
	}
	if len(f.answers) == 0 {
		return "", errors.New("fake prompter: no answer left")
	}
	a := f.answers[0]
	f.answers = f.answers[1:]
	return a, nil
}

func (f *fakePrompter) Ask(_ context.Context, label string) (string, error) { return f.next(label) }

func (f *fakePrompter) AskSecret(_ context.Context, label string) (string, error) {
	f.secret = append(f.secret, label)
	return f.next(label)
}

// fakeStore stands in for both the account store and the password setter.
type fakeStore struct {
	exists    bool
	existsErr error
	insertErr error
	setErr    error

	inserted []account.NewAccount
	hashes   []string
}

func (f *fakeStore) AdminExists(context.Context) (bool, error) { return f.exists, f.existsErr }

func (f *fakeStore) InsertAdmin(_ context.Context, a account.NewAccount) (account.User, error) {
	if f.insertErr != nil {
		return account.User{}, f.insertErr
	}
	f.inserted = append(f.inserted, a)
	return account.User{ID: 1, Login: a.Login, Name: a.Name, Surname: a.Surname, IsAdmin: true}, nil
}

func (f *fakeStore) SetAdminPassword(_ context.Context, hash string) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.hashes = append(f.hashes, hash)
	return nil
}

func answers(name, surname, login, pass string) *fakePrompter {
	return &fakePrompter{answers: []string{name, surname, login, pass}}
}

func assertNoSecret(t *testing.T, secret string, out *bytes.Buffer, err error) {
	t.Helper()
	if strings.Contains(out.String(), secret) {
		t.Errorf("output contains the password: %q", out.String())
	}
	if err != nil && strings.Contains(err.Error(), secret) {
		t.Errorf("error contains the password: %v", err)
	}
}

func TestCreateStoresTheAdmin(t *testing.T) {
	t.Parallel()
	store := &fakeStore{}
	prompt := answers("  Anna ", "O’Neil", "boss_01", secretPassword)
	var out bytes.Buffer

	if err := adminscript.Create(context.Background(), prompt, store, &out); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if want := []string{labelName, labelSurname, labelLogin, labelPassword}; !slices.Equal(prompt.asked, want) {
		t.Errorf("prompts = %q, want %q", prompt.asked, want)
	}
	if want := []string{labelPassword}; !slices.Equal(prompt.secret, want) {
		t.Errorf("hidden prompts = %q, want %q", prompt.secret, want)
	}
	if len(store.inserted) != 1 {
		t.Fatalf("inserts = %d, want 1", len(store.inserted))
	}
	got := store.inserted[0]
	if got.Login != "boss_01" || got.Name != "Anna" || got.Surname != "O'Neil" {
		t.Errorf("inserted = %q %q %q, want boss_01 Anna O'Neil", got.Login, got.Name, got.Surname)
	}
	if ok, err := password.Verify(secretPassword, got.PasswordHash); err != nil || !ok {
		t.Errorf("Verify(stored hash) = %t, %v", ok, err)
	}
	if !strings.Contains(out.String(), "Admin account created") {
		t.Errorf("output = %q, want a confirmation", out.String())
	}
	assertNoSecret(t, secretPassword, &out, nil)
}

// TestCreateRejectsInvalidValues covers AC-049 and the login and password
// rules of REQ-015. The script stops at the first value it refuses.
func TestCreateRejectsInvalidValues(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("a", 51)

	tests := []struct {
		name                     string
		first, last, login, pass string
		field                    account.Field
		code                     account.Code
		wantPrompts              int
		wantText                 string
	}{
		{"name of 1", "A", "Smith", "boss_01", secretPassword, account.FieldName, account.CodeLength, 1, "Use 2 to 50 letters, spaces, hyphens or apostrophes."},
		{"name of 51", long, "Smith", "boss_01", secretPassword, account.FieldName, account.CodeLength, 1, "Use 2 to 50 letters"},
		{"name with a digit", "Ann4", "Smith", "boss_01", secretPassword, account.FieldName, account.CodeCharacters, 1, "Use 2 to 50 letters"},
		{"empty name", "", "Smith", "boss_01", secretPassword, account.FieldName, account.CodeLength, 1, "Use 2 to 50 letters"},
		{"surname of 1", "Anna", "S", "boss_01", secretPassword, account.FieldSurname, account.CodeLength, 2, "Use 2 to 50 letters"},
		{"surname of 51", "Anna", long, "boss_01", secretPassword, account.FieldSurname, account.CodeLength, 2, "Use 2 to 50 letters"},
		{"surname with an underscore", "Anna", "Sm_th", "boss_01", secretPassword, account.FieldSurname, account.CodeCharacters, 2, "Use 2 to 50 letters"},
		{"surname with another apostrophe", "Anna", "Oʼneil", "boss_01", secretPassword, account.FieldSurname, account.CodeCharacters, 2, "Use 2 to 50 letters"},
		{"login of 4", "Anna", "Smith", "boss", secretPassword, account.FieldLogin, account.CodeLength, 3, "Use 5 to 30 letters, digits, dot, underscore or hyphen."},
		{"login with a trailing space", "Anna", "Smith", "boss_01 ", secretPassword, account.FieldLogin, account.CodeWhitespace, 3, "Use 5 to 30 letters"},
		{"password of 7", "Anna", "Smith", "boss_01", "Qz7!kLm", account.FieldPassword, account.CodeLength, 4, "Use 8 to 128 characters with no spaces."},
		{"password with a space", "Anna", "Smith", "boss_01", "two words here", account.FieldPassword, account.CodeWhitespace, 4, "Use 8 to 128 characters"},
		{"password of 129", "Anna", "Smith", "boss_01", strings.Repeat("Z", 129), account.FieldPassword, account.CodeLength, 4, "Use 8 to 128 characters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &fakeStore{}
			prompt := answers(tt.first, tt.last, tt.login, tt.pass)
			var out bytes.Buffer

			err := adminscript.Create(context.Background(), prompt, store, &out)

			var verr account.ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("error = %v, want a ValidationError", err)
			}
			if verr.Field != tt.field || verr.Code != tt.code {
				t.Errorf("rejected %s (%s), want %s (%s)", verr.Field, verr.Code, tt.field, tt.code)
			}
			if !strings.Contains(err.Error(), tt.wantText) || !strings.Contains(err.Error(), string(tt.field)) {
				t.Errorf("error text = %q, want the field and %q", err, tt.wantText)
			}
			if len(prompt.asked) != tt.wantPrompts {
				t.Errorf("prompts = %q, want %d of them", prompt.asked, tt.wantPrompts)
			}
			if len(store.inserted) != 0 {
				t.Error("an account was inserted")
			}
			if tt.field == account.FieldPassword {
				assertNoSecret(t, tt.pass, &out, err)
			}
		})
	}
}

func TestCreateReportsValuesInUse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		storeErr error
		wantText string
	}{
		{"login", account.ErrLoginTaken, "This login is already taken"},
		{"name and surname", account.ErrNameTaken, "This name and surname are already registered"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &fakeStore{insertErr: tt.storeErr}
			var out bytes.Buffer

			err := adminscript.Create(context.Background(), answers("Anna", "Smith", "boss_01", secretPassword), store, &out)

			if !errors.Is(err, tt.storeErr) {
				t.Fatalf("error = %v, want %v", err, tt.storeErr)
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("error text = %q, want %q", err, tt.wantText)
			}
			if strings.Contains(out.String(), "created") {
				t.Errorf("output claims success: %q", out.String())
			}
			assertNoSecret(t, secretPassword, &out, err)
		})
	}
}

func TestCreateWithAnExistingAdminDoesNothing(t *testing.T) {
	t.Parallel()
	store := &fakeStore{exists: true}
	prompt := &fakePrompter{}

	err := adminscript.Create(context.Background(), prompt, store, &bytes.Buffer{})

	if !errors.Is(err, account.ErrAdminExists) {
		t.Fatalf("error = %v, want ErrAdminExists", err)
	}
	if !strings.Contains(err.Error(), "admin reset") {
		t.Errorf("error text = %q, want it to name admin reset", err)
	}
	if len(prompt.asked) != 0 || len(store.inserted) != 0 {
		t.Errorf("prompts = %q, inserts = %d; want none", prompt.asked, len(store.inserted))
	}
}

func TestCreateFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		store  *fakeStore
		prompt *fakePrompter
		want   error
	}{
		{"admin check fails", &fakeStore{existsErr: errBoom}, &fakePrompter{}, errBoom},
		{"prompt fails", &fakeStore{}, &fakePrompter{err: errBoom}, errBoom},
		{"insert fails", &fakeStore{insertErr: errBoom}, answers("Anna", "Smith", "boss_01", secretPassword), errBoom},
		{"another run created the admin first", &fakeStore{insertErr: account.ErrAdminExists}, answers("Anna", "Smith", "boss_01", secretPassword), account.ErrAdminExists},
		{"input ends before the password", &fakeStore{}, &fakePrompter{answers: []string{"Anna", "Smith", "boss_01"}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer

			err := adminscript.Create(context.Background(), tt.prompt, tt.store, &out)

			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if len(tt.store.inserted) != 0 {
				t.Error("an account was inserted")
			}
			assertNoSecret(t, secretPassword, &out, err)
		})
	}
}

func TestResetSetsOnlyThePassword(t *testing.T) {
	t.Parallel()
	store := &fakeStore{exists: true}
	prompt := &fakePrompter{answers: []string{secretPassword}}
	var out bytes.Buffer

	if err := adminscript.Reset(context.Background(), prompt, store, store, &out); err != nil {
		t.Fatalf("Reset: %v", err)
	}

	if want := []string{labelNewPassword}; !slices.Equal(prompt.asked, want) || !slices.Equal(prompt.secret, want) {
		t.Errorf("prompts = %q (hidden %q), want %q hidden", prompt.asked, prompt.secret, want)
	}
	if len(store.hashes) != 1 {
		t.Fatalf("password writes = %d, want 1", len(store.hashes))
	}
	if ok, err := password.Verify(secretPassword, store.hashes[0]); err != nil || !ok {
		t.Errorf("Verify(stored hash) = %t, %v", ok, err)
	}
	if !strings.Contains(out.String(), "Admin password changed") {
		t.Errorf("output = %q, want a confirmation", out.String())
	}
	assertNoSecret(t, secretPassword, &out, nil)
}

func TestResetFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		store       *fakeStore
		prompt      *fakePrompter
		want        error
		wantPrompts int
	}{
		{"no admin", &fakeStore{}, &fakePrompter{}, account.ErrNoAdmin, 0},
		{"admin check fails", &fakeStore{existsErr: errBoom}, &fakePrompter{}, errBoom, 0},
		{"prompt fails", &fakeStore{exists: true}, &fakePrompter{err: errBoom}, errBoom, 1},
		{"password of 7", &fakeStore{exists: true}, &fakePrompter{answers: []string{"Qz7!kLm"}}, account.ValidationError{Field: account.FieldPassword, Code: account.CodeLength}, 1},
		{"password with a space", &fakeStore{exists: true}, &fakePrompter{answers: []string{"two words here"}}, account.ValidationError{Field: account.FieldPassword, Code: account.CodeWhitespace}, 1},
		{"write fails", &fakeStore{exists: true, setErr: errBoom}, &fakePrompter{answers: []string{secretPassword}}, errBoom, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer

			err := adminscript.Reset(context.Background(), tt.prompt, tt.store, tt.store, &out)

			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if len(tt.prompt.asked) != tt.wantPrompts {
				t.Errorf("prompts = %q, want %d", tt.prompt.asked, tt.wantPrompts)
			}
			if len(tt.store.hashes) != 0 {
				t.Error("a password was written")
			}
			if strings.Contains(out.String(), "changed.") {
				t.Errorf("output claims success: %q", out.String())
			}
			assertNoSecret(t, secretPassword, &out, err)
			assertNoSecret(t, "two words here", &out, err)
		})
	}
}
