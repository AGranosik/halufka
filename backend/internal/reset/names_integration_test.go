//go:build integration

package reset_test

import (
	"context"
	"errors"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/reset"
)

// REQ-022, REQ-010: the reset check accepts a typed name or surname exactly
// when registration treats it as the same one as the stored value.
func TestResetCheckComparesNamesLikeRegistration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migrated(ctx, t)
	accounts := account.NewService(account.NewPostgresStore(pool))
	resets := reset.NewService(reset.NewPostgresStore(pool))

	tests := []struct {
		name          string
		stored, typed string
		same          bool
	}{
		{name: "l with stroke typed plain", stored: "Paweł", typed: "Pawel", same: true},
		{name: "l with stroke typed on a plain name", stored: "Pawel", typed: "Paweł", same: true},
		{name: "l with stroke in the middle", stored: "Michał", typed: "MICHAL", same: true},
		{name: "o with stroke", stored: "Søren", typed: "Soren", same: true},
		{name: "d with stroke", stored: "Đorđe", typed: "Dorde", same: true},
		{name: "sharp s and ss", stored: "Straße", typed: "STRASSE", same: true},
		{name: "ae ligature", stored: "Læsø", typed: "Laeso", same: true},
		{name: "accent and case", stored: "José", typed: "JOSE", same: true},
		{name: "typographic apostrophe", stored: "D'Arcy", typed: "D’Arcy", same: true},
		{name: "short i is its own letter", stored: "Андрей", typed: "Андреи", same: false},
		{name: "thorn is not th", stored: "Þora", typed: "Thora", same: false},
		{name: "different letter", stored: "Kowalski", typed: "Kowalsky", same: false},
	}
	// The parts are the name and the surname. The other part of the pair is
	// different in every row, so the rows do not collide with each other.
	for _, part := range []string{"name", "surname"} {
		for i, tt := range tests {
			t.Run(part+"/"+tt.name, func(t *testing.T) {
				// One distinct letter per row: names allow no digits.
				suffix := "abcdefghijklmnopqrstuvwxyz"[i : i+1]
				login := part + "_user_" + suffix
				pair := func(value string) (name, surname string) {
					if part == "name" {
						return value, "Other" + suffix
					}
					return "Other" + suffix, value
				}
				name, surname := pair(tt.stored)
				user := register(ctx, t, pool, login, name, surname)
				token, err := resets.StartReset(ctx, user.ID)
				if err != nil {
					t.Fatalf("StartReset: %v", err)
				}
				typedName, typedSurname := pair(tt.typed)

				checkErr := resets.Check(ctx, token, login, typedName, typedSurname)
				_, registerErr := accounts.Register(ctx, account.Registration{
					Login: login + "_2", Password: currentPassword, Name: typedName, Surname: typedSurname,
				})

				if tt.same {
					if checkErr != nil {
						t.Errorf("Check %q against %q: %v, want nil", tt.typed, tt.stored, checkErr)
					}
					if !errors.Is(registerErr, account.ErrNameTaken) {
						t.Errorf("Register %q beside %q: %v, want ErrNameTaken", tt.typed, tt.stored, registerErr)
					}
					return
				}
				if !errors.Is(checkErr, reset.ErrIdentityMismatch) {
					t.Errorf("Check %q against %q: %v, want ErrIdentityMismatch", tt.typed, tt.stored, checkErr)
				}
				if registerErr != nil {
					t.Errorf("Register %q beside %q: %v, want nil", tt.typed, tt.stored, registerErr)
				}
			})
		}
	}
}
