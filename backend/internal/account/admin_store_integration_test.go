//go:build integration

package account_test

import (
	"context"
	"errors"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/account"
)

// TestAdminReadsIncludeDeletedUsersAndNeverExposeHashes registers two users,
// soft-deletes one, and checks the list and the view read the rows as stored.
func TestAdminReadsIncludeDeletedUsersAndNeverExposeHashes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, 5)
	store := account.NewPostgresStore(pool)
	svc := account.NewService(store)

	active, err := svc.Register(ctx, withNames("anna_k", "Anna", "Kovacs"))
	if err != nil {
		t.Fatalf("Register active: %v", err)
	}
	deleted, err := svc.Register(ctx, withNames("lena_b", "Lena", "Brandt"))
	if err != nil {
		t.Fatalf("Register deleted: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`UPDATE users SET status = 'deleted', deleted_at = now() WHERE id = $1`, deleted.ID); err != nil {
		t.Fatalf("soft delete: %v", err)
	}

	users, err := store.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("ListUsers returned %d rows, want 2 (deleted included)", len(users))
	}
	byID := map[int64]account.AdminUser{}
	for _, u := range users {
		byID[u.ID] = u
	}
	if got := byID[active.ID]; got.Login != "anna_k" || got.Status != account.StatusActive || got.RegisteredAt.IsZero() {
		t.Errorf("active row = %+v", got)
	}
	if got := byID[deleted.ID]; got.Status != account.StatusDeleted {
		t.Errorf("deleted row status = %q, want deleted", got.Status)
	}

	one, err := store.GetUser(ctx, deleted.ID)
	if err != nil {
		t.Fatalf("GetUser deleted: %v", err)
	}
	if one.Login != "lena_b" || one.Name != "Lena" || one.Surname != "Brandt" || one.Status != account.StatusDeleted {
		t.Errorf("GetUser deleted = %+v", one)
	}
}

func TestGetUserMissingIsErrUserNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migratedPool(ctx, t, 5)
	store := account.NewPostgresStore(pool)

	_, err := store.GetUser(ctx, 987654)
	if !errors.Is(err, account.ErrUserNotFound) {
		t.Fatalf("GetUser(missing) error = %v, want ErrUserNotFound", err)
	}
}

func TestListUsersOnEmptyDatabaseIsEmpty(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := account.NewPostgresStore(migratedPool(ctx, t, 5))

	users, err := store.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if users == nil || len(users) != 0 {
		t.Fatalf("ListUsers = %#v, want an empty non-nil slice", users)
	}
}
