//go:build integration

package reset_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/session"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// migrated returns a pool on a fresh database with every migration applied.
func migrated(ctx context.Context, t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := dbtest.NewPool(t, 5)
	m, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}
	return pool
}

// register creates an active user with currentPassword.
func register(ctx context.Context, t *testing.T, pool *pgxpool.Pool, login, name, surname string) account.User {
	t.Helper()
	svc := account.NewService(account.NewPostgresStore(pool))
	u, err := svc.Register(ctx, account.Registration{Login: login, Password: currentPassword, Name: name, Surname: surname})
	if err != nil {
		t.Fatalf("Register %s: %v", login, err)
	}
	return u
}

// makeAdmin marks the account as the one admin, as the admin script does.
func makeAdmin(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id int64) {
	t.Helper()
	if _, err := pool.Exec(ctx, `UPDATE users SET is_admin = true WHERE id = $1`, id); err != nil {
		t.Fatalf("making admin: %v", err)
	}
}

func TestResetFlowEndsSessionsAndChangesThePassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migrated(ctx, t)
	user := register(ctx, t, pool, "anna_k", "José", "Nunez")
	sessions := session.NewPostgresStore(pool, time.Now)
	resets := reset.NewService(reset.NewPostgresStore(pool))

	old, err := sessions.Create(ctx, user.ID)
	if err != nil {
		t.Fatalf("Create session: %v", err)
	}
	token, err := resets.StartReset(ctx, user.ID)
	if err != nil {
		t.Fatalf("StartReset: %v", err)
	}

	if _, err := sessions.Resolve(ctx, old); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("old session after StartReset: %v, want ErrNoSession (REQ-026)", err)
	}
	if err := resets.Check(ctx, token, "anna_k", "Jose", "Nunez"); err != nil {
		t.Fatalf("Check with the right details: %v", err)
	}
	if err := resets.Check(ctx, token, "anna_k", "Maria", "Nunez"); !errors.Is(err, reset.ErrIdentityMismatch) {
		t.Errorf("Check with a wrong name: %v, want ErrIdentityMismatch", err)
	}

	c, err := sessions.CredentialByLogin(ctx, "anna_k")
	if err != nil {
		t.Fatalf("CredentialByLogin: %v", err)
	}
	if c.Active {
		t.Error("login is allowed during an open reset (REQ-059)")
	}

	if err := resets.Complete(ctx, token, "anna_k", "José", "Nunez", newPassword); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if err := resets.Complete(ctx, token, "anna_k", "José", "Nunez", "another-pass-3"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("second Complete with the same link: %v, want ErrLinkInvalid", err)
	}
	if err := resets.Check(ctx, token, "anna_k", "José", "Nunez"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("Check after completion: %v, want ErrLinkInvalid", err)
	}

	c, err = sessions.CredentialByLogin(ctx, "anna_k")
	if err != nil {
		t.Fatalf("CredentialByLogin after reset: %v", err)
	}
	if !c.Active {
		t.Fatal("login is refused after the reset is complete")
	}
	if ok, _ := password.Verify(newPassword, c.PasswordHash); !ok {
		t.Error("the new password does not verify")
	}
	if ok, _ := password.Verify(currentPassword, c.PasswordHash); ok {
		t.Error("the old password still verifies")
	}
}

func TestReplacedAndCancelledLinksAreInvalid(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migrated(ctx, t)
	user := register(ctx, t, pool, "anna_k", "José", "Nunez")
	sessions := session.NewPostgresStore(pool, time.Now)
	resets := reset.NewService(reset.NewPostgresStore(pool))

	first, err := resets.StartReset(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := resets.StartReset(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := resets.Check(ctx, first, "anna_k", "José", "Nunez"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("replaced link: %v, want ErrLinkInvalid (REQ-048)", err)
	}
	if err := resets.Check(ctx, second, "anna_k", "José", "Nunez"); err != nil {
		t.Errorf("replacing link: %v, want nil", err)
	}

	if err := resets.CancelReset(ctx, user.ID); err != nil {
		t.Fatalf("CancelReset: %v", err)
	}
	if err := resets.Check(ctx, second, "anna_k", "José", "Nunez"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("cancelled link: %v, want ErrLinkInvalid (REQ-047)", err)
	}
	c, err := sessions.CredentialByLogin(ctx, "anna_k")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Active {
		t.Error("login stays refused after the reset is cancelled")
	}
}

func TestDeletingAUserEndsSessionsAndStopsTheirReset(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migrated(ctx, t)
	admin := register(ctx, t, pool, "peter_h", "Peter", "Hall")
	makeAdmin(ctx, t, pool, admin.ID)
	user := register(ctx, t, pool, "lena_b", "Lena", "Brandt")
	sessions := session.NewPostgresStore(pool, time.Now)
	resets := reset.NewService(reset.NewPostgresStore(pool))

	tok, err := sessions.Create(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	link, err := resets.StartReset(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}

	changed, err := resets.DeleteUser(ctx, admin.ID, user.ID)
	if err != nil || !changed {
		t.Fatalf("DeleteUser: changed=%v err=%v, want true and nil", changed, err)
	}
	if _, err := sessions.Resolve(ctx, tok); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("session of a deleted user: %v, want ErrNoSession (REQ-044)", err)
	}
	if err := resets.Check(ctx, link, "lena_b", "Lena", "Brandt"); !errors.Is(err, reset.ErrLinkInvalid) {
		t.Errorf("reset of a deleted user: %v, want ErrLinkInvalid (REQ-060)", err)
	}
	c, err := sessions.CredentialByLogin(ctx, "lena_b")
	if err != nil {
		t.Fatal(err)
	}
	if c.Active {
		t.Error("a deleted user is active for login")
	}

	again, err := resets.DeleteUser(ctx, admin.ID, user.ID)
	if err != nil || again {
		t.Errorf("second delete: changed=%v err=%v, want false and nil (REQ-045)", again, err)
	}
	if _, err := resets.StartReset(ctx, user.ID); !errors.Is(err, account.ErrUserNotFound) {
		t.Errorf("StartReset of a deleted user: %v, want ErrUserNotFound", err)
	}
}

func TestTheAdminAccountCannotBeDeleted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := migrated(ctx, t)
	admin := register(ctx, t, pool, "peter_h", "Peter", "Hall")
	makeAdmin(ctx, t, pool, admin.ID)
	other := register(ctx, t, pool, "lena_b", "Lena", "Brandt")
	resets := reset.NewService(reset.NewPostgresStore(pool))

	if _, err := resets.DeleteUser(ctx, other.ID, admin.ID); !errors.Is(err, reset.ErrAdminProtected) {
		t.Errorf("deleting the admin account: %v, want ErrAdminProtected", err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, admin.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != account.StatusActive {
		t.Errorf("admin status = %q after a refused delete, want active", status)
	}
}

func TestStartResetForAnUnknownUserIsNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	resets := reset.NewService(reset.NewPostgresStore(migrated(ctx, t)))

	if _, err := resets.StartReset(ctx, 987654); !errors.Is(err, account.ErrUserNotFound) {
		t.Fatalf("StartReset(unknown): %v, want ErrUserNotFound", err)
	}
}
