// Package adminscript is the console side of the admin script (REQ-015):
// "halufka admin create" and "halufka admin reset". It asks for the values,
// applies the account rules and tells the person what happened. It never
// prints or logs a password.
package adminscript

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/password"
)

// Prompter asks the person for one value at a time. *Console implements it.
type Prompter interface {
	// Ask shows label and returns the line typed.
	Ask(ctx context.Context, label string) (string, error)
	// AskSecret is Ask for a value that a terminal must not show.
	AskSecret(ctx context.Context, label string) (string, error)
}

// AdminFinder reports whether the admin account is there.
// *account.PostgresStore implements it.
type AdminFinder interface {
	AdminExists(ctx context.Context) (bool, error)
}

// Accounts is what Create needs. *account.PostgresStore implements it.
type Accounts interface {
	AdminFinder
	account.AdminInserter
}

// PasswordSetter replaces the password of the admin account, ends its sessions
// and cancels its open reset. *reset.PostgresStore implements it.
type PasswordSetter interface {
	SetAdminPassword(ctx context.Context, passwordHash string) error
}

// Texts for refused values: the approved copy of the registration form.
const (
	msgName           = "Use 2 to 50 letters, spaces, hyphens or apostrophes."
	msgLogin          = "Use 5 to 30 letters, digits, dot, underscore or hyphen."
	msgLengthNoSpaces = "Use 8 to 128 characters with no spaces."
	msgLoginUsed      = "This login is already taken"
	msgNameUsed       = "This name and surname are already registered"
)

// Create asks for a name, surname, login and password and creates the admin
// account (REQ-015, REQ-040). When an admin already exists it asks nothing and
// returns account.ErrAdminExists. The first refused value ends the run, and
// nothing is changed.
func Create(ctx context.Context, p Prompter, accounts Accounts, out io.Writer) error {
	exists, err := accounts.AdminExists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return adminExists()
	}

	in, err := askRegistration(ctx, p)
	if err != nil {
		return err
	}

	_, err = account.CreateAdmin(ctx, accounts, in)
	switch {
	case errors.Is(err, account.ErrLoginTaken):
		return refused(string(account.FieldLogin), msgLoginUsed, err)
	case errors.Is(err, account.ErrNameTaken):
		return refused("name and surname", msgNameUsed, err)
	case errors.Is(err, account.ErrAdminExists): // created while we were asking
		return adminExists()
	case err != nil:
		return err
	}
	return say(out, "Admin account created.")
}

// Reset asks for a new password only and sets it on the admin account, which
// it finds itself. The admin's sessions end and the admin's open reset is
// cancelled (REQ-015). Without an admin it asks nothing and returns
// account.ErrNoAdmin.
func Reset(ctx context.Context, p Prompter, accounts AdminFinder, passwords PasswordSetter, out io.Writer) error {
	exists, err := accounts.AdminExists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return noAdmin()
	}

	plain, err := p.AskSecret(ctx, "New password: ")
	if err != nil {
		return fmt.Errorf("reading the new password: %w", err)
	}
	if err := account.ValidatePassword(plain); err != nil {
		return refused(string(account.FieldPassword), msgLengthNoSpaces, err)
	}
	hash, err := password.Hash(plain)
	if err != nil {
		return fmt.Errorf("hashing password: %w", err)
	}
	err = passwords.SetAdminPassword(ctx, hash)
	if errors.Is(err, account.ErrNoAdmin) {
		return noAdmin()
	}
	if err != nil {
		return err
	}
	return say(out, "Admin password changed. The admin's sessions have ended and any open reset of the admin account is cancelled.")
}

// askRegistration asks for the four values in the order of REQ-015 and checks
// each one at once, so nobody types a password after a refused name.
func askRegistration(ctx context.Context, p Prompter) (account.Registration, error) {
	var in account.Registration
	questions := []struct {
		field   account.Field
		label   string
		refusal string
		ask     func(context.Context, string) (string, error)
		check   func(string) error
		into    *string
	}{
		{account.FieldName, "Name: ", msgName, p.Ask, checkName, &in.Name},
		{account.FieldSurname, "Surname: ", msgName, p.Ask, checkSurname, &in.Surname},
		{account.FieldLogin, "Login: ", msgLogin, p.Ask, account.ValidateLogin, &in.Login},
		{account.FieldPassword, "Password: ", msgLengthNoSpaces, p.AskSecret, account.ValidatePassword, &in.Password},
	}
	for _, q := range questions {
		value, err := q.ask(ctx, q.label)
		if err != nil {
			return account.Registration{}, fmt.Errorf("reading the %s: %w", q.field, err)
		}
		if err := q.check(value); err != nil {
			return account.Registration{}, refused(string(q.field), q.refusal, err)
		}
		*q.into = value
	}
	return in, nil
}

// checkName and checkSurname drop the normalised value: account.CreateAdmin
// normalises again when it stores.
func checkName(s string) error {
	_, err := account.ValidateName(s)
	return err
}

func checkSurname(s string) error {
	_, err := account.ValidateSurname(s)
	return err
}

// inputError is a value the script refuses. Its text is for the person; the
// cause stays available to errors.Is and errors.As. Neither holds the value.
type inputError struct {
	what    string
	message string
	cause   error
}

func (e inputError) Error() string {
	return fmt.Sprintf("%s refused, nothing was changed: %s", e.what, e.message)
}

func (e inputError) Unwrap() error { return e.cause }

func refused(what, message string, cause error) error {
	return inputError{what: what, message: message, cause: cause}
}

func adminExists() error {
	return fmt.Errorf("%w; nothing was changed (to set a new password, run: admin reset)", account.ErrAdminExists)
}

func noAdmin() error {
	return fmt.Errorf("%w; nothing was changed (to create it, run: admin create)", account.ErrNoAdmin)
}

func say(out io.Writer, line string) error {
	if _, err := fmt.Fprintln(out, line); err != nil {
		return fmt.Errorf("writing the result: %w", err)
	}
	return nil
}
