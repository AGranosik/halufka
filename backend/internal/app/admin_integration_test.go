//go:build integration

package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/config"
	"github.com/AGranosik/halufka/backend/internal/httpapi"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/session"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

const (
	adminPassword    = "first-admin-pass-1"
	newAdminPassword = "second-admin-pass-2"
	userPassword     = "ordinary-user-pass-3"
)

// adminDB is a migrated database, the configuration that points at it and a
// pool for looking at it.
func adminDB(ctx context.Context, t *testing.T) (config.Config, *pgxpool.Pool) {
	t.Helper()
	url := dbtest.NewURL(t)
	cfg := testConfig(url)
	if err := Migrate(ctx, cfg, MigrateUp, io.Discard); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("creating pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return cfg, pool
}

// runAdmin runs the command with the given lines as piped input.
func runAdmin(ctx context.Context, cfg config.Config, cmd AdminCmd, lines ...string) (string, error) {
	var out bytes.Buffer
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	err := Admin(ctx, cfg, cmd, in, &out)
	return out.String(), err
}

func createAdmin(ctx context.Context, t *testing.T, cfg config.Config) {
	t.Helper()
	if _, err := runAdmin(ctx, cfg, AdminCreate, "Ada", "Boss", "boss_01", adminPassword); err != nil {
		t.Fatalf("admin create: %v", err)
	}
}

func registerUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool, login, name, surname string) account.User {
	t.Helper()
	u, err := account.NewService(account.NewPostgresStore(pool)).Register(ctx,
		account.Registration{Login: login, Password: userPassword, Name: name, Surname: surname})
	if err != nil {
		t.Fatalf("Register %s: %v", login, err)
	}
	return u
}

type adminRow struct {
	ID                                 int64
	Login, Name, Surname, Status, Hash string
}

func readAdmin(ctx context.Context, t *testing.T, pool *pgxpool.Pool) adminRow {
	t.Helper()
	var r adminRow
	err := pool.QueryRow(ctx,
		`SELECT id, login, name, surname, status, password_hash FROM users WHERE is_admin`,
	).Scan(&r.ID, &r.Login, &r.Name, &r.Surname, &r.Status, &r.Hash)
	if err != nil {
		t.Fatalf("reading the admin: %v", err)
	}
	return r
}

func count(ctx context.Context, t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func assertPassword(t *testing.T, plain, hash string, want bool) {
	t.Helper()
	ok, err := password.Verify(plain, hash)
	if err != nil || ok != want {
		t.Errorf("Verify = %t, %v; want %t", ok, err, want)
	}
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// TestAdminCreateIntegration covers REQ-015 and REQ-040: the account the
// script creates is the admin, with a name and surname, and can log in. The
// input comes through an operating system pipe, as the smoke suite sends it,
// with Windows line ends.
func TestAdminCreateIntegration(t *testing.T) {
	t.Parallel()
	ctx := testContext(t)
	cfg, pool := adminDB(ctx, t)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })
	if _, err := w.WriteString("  José \r\nO’Brien\r\nBoss.Admin\r\n" + adminPassword + "\r\n"); err != nil {
		t.Fatalf("writing the input: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("closing the input: %v", err)
	}

	var out bytes.Buffer
	if err := Admin(ctx, cfg, AdminCreate, r, &out); err != nil {
		t.Fatalf("admin create: %v (output %q)", err, out.String())
	}

	if !strings.Contains(out.String(), "Admin account created.") {
		t.Errorf("output = %q", out.String())
	}
	if strings.Contains(out.String(), adminPassword) {
		t.Errorf("output contains the password: %q", out.String())
	}
	got := readAdmin(ctx, t, pool)
	if got.Name != "José" || got.Surname != "O'Brien" || got.Login != "Boss.Admin" || got.Status != "active" {
		t.Errorf("admin row = %q %q %q %q", got.Name, got.Surname, got.Login, got.Status)
	}
	assertPassword(t, adminPassword, got.Hash, true)

	c, err := session.NewPostgresStore(pool, time.Now).CredentialByLogin(ctx, "boss.admin")
	if err != nil || !c.Active || !c.User.IsAdmin {
		t.Errorf("credential = %+v, %v; want an active admin", c.User, err)
	}
}

func TestAdminCreateWhenAnAdminExistsIntegration(t *testing.T) {
	t.Parallel()
	ctx := testContext(t)
	cfg, pool := adminDB(ctx, t)
	createAdmin(ctx, t, cfg)
	before := readAdmin(ctx, t, pool)

	out, err := runAdmin(ctx, cfg, AdminCreate, "Eve", "Second", "boss_02", newAdminPassword)

	if !errors.Is(err, account.ErrAdminExists) {
		t.Fatalf("error = %v, want ErrAdminExists", err)
	}
	if out != "" {
		t.Errorf("output = %q, want no prompt", out)
	}
	if after := readAdmin(ctx, t, pool); after != before {
		t.Error("the admin row changed")
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM users`); n != 1 {
		t.Errorf("users = %d, want 1", n)
	}

	// The one-admin rule also holds when the check is passed by a race.
	_, err = account.CreateAdmin(ctx, account.NewPostgresStore(pool),
		account.Registration{Login: "boss_03", Password: newAdminPassword, Name: "Eve", Surname: "Third"})
	if !errors.Is(err, account.ErrAdminExists) {
		t.Errorf("second insert error = %v, want ErrAdminExists", err)
	}
}

// TestAdminCreateRejectsValuesInUseIntegration covers AC-051: the login and
// the name pair of an account, active or deleted, cannot be used.
func TestAdminCreateRejectsValuesInUseIntegration(t *testing.T) {
	t.Parallel()
	ctx := testContext(t)
	cfg, pool := adminDB(ctx, t)
	registerUser(ctx, t, pool, "anna_k", "José", "Núñez")
	registerUser(ctx, t, pool, "hans_s", "Hans", "Strasse")
	gone := registerUser(ctx, t, pool, "dana_gone", "Dana", "Keeper")
	if _, err := reset.NewService(reset.NewPostgresStore(pool)).DeleteUser(ctx, 0, gone.ID); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}

	tests := []struct {
		name           string
		first, surname string
		login          string
		want           error
		wantText       string
	}{
		{"login in another case", "Ada", "Boss", "ANNA_K", account.ErrLoginTaken, "This login is already taken"},
		{"pair in another case", "JOSÉ", "NÚÑEZ", "boss_01", account.ErrNameTaken, "This name and surname are already registered"},
		{"pair without accents", "jose", "nunez", "boss_01", account.ErrNameTaken, "This name and surname are already registered"},
		{"pair with sharp s", "Hans", "Straße", "boss_01", account.ErrNameTaken, "This name and surname are already registered"},
		{"login of a deleted user", "Ada", "Boss", "Dana_Gone", account.ErrLoginTaken, "This login is already taken"},
		{"pair of a deleted user", "dana", "KEEPER", "boss_01", account.ErrNameTaken, "This name and surname are already registered"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runAdmin(ctx, cfg, AdminCreate, tt.first, tt.surname, tt.login, adminPassword)

			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("error text = %q, want %q", err, tt.wantText)
			}
			if strings.Contains(out+err.Error(), adminPassword) {
				t.Error("the password was printed")
			}
			if n := count(ctx, t, pool, `SELECT count(*) FROM users WHERE is_admin`); n != 0 {
				t.Errorf("admins = %d, want 0", n)
			}
		})
	}
}

// TestAdminCreateRejectsBadNamesIntegration covers AC-049.
func TestAdminCreateRejectsBadNamesIntegration(t *testing.T) {
	t.Parallel()
	ctx := testContext(t)
	cfg, pool := adminDB(ctx, t)
	long := strings.Repeat("é", 51)

	tests := []struct {
		name           string
		first, surname string
		field          account.Field
	}{
		{"name of 1", "A", "Boss", account.FieldName},
		{"name of 51", long, "Boss", account.FieldName},
		{"name with a digit", "Ada1", "Boss", account.FieldName},
		{"name with an inner tab", "Ada\tMary", "Boss", account.FieldName},
		{"surname of 1", "Ada", "B", account.FieldSurname},
		{"surname of 51", "Ada", long, account.FieldSurname},
		{"surname with a dot", "Ada", "Bo.ss", account.FieldSurname},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := runAdmin(ctx, cfg, AdminCreate, tt.first, tt.surname, "boss_01", adminPassword)

			var verr account.ValidationError
			if !errors.As(err, &verr) || verr.Field != tt.field {
				t.Fatalf("error = %v, want a ValidationError for %s", err, tt.field)
			}
			if n := count(ctx, t, pool, `SELECT count(*) FROM users`); n != 0 {
				t.Errorf("users = %d, want 0", n)
			}
		})
	}
}

// checkLink calls the reset check route with token, as the reset page does, and
// returns the status.
func checkLink(pool *pgxpool.Pool, token string) int {
	router := httpapi.NewRouter(httpapi.Deps{
		Pinger:  pool,
		Limiter: ratelimit.New(ratelimit.NewPostgresStore(pool), ratelimit.SystemClock{}),
		Resets:  reset.NewService(reset.NewPostgresStore(pool)),
	})
	body := `{"token":"` + token + `","login":"boss_01","name":"Ada","surname":"Boss"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/password-resets/check", strings.NewReader(body))
	req.Header.Set("Origin", "http://"+req.Host)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}

// TestAdminResetIntegration covers AC-048: the reset ends the admin's
// sessions, cancels the admin's open reset (the link returns 404) and sets the
// new password. Other accounts keep their sessions and resets.
func TestAdminResetIntegration(t *testing.T) {
	t.Parallel()
	ctx := testContext(t)
	cfg, pool := adminDB(ctx, t)
	createAdmin(ctx, t, cfg)
	before := readAdmin(ctx, t, pool)
	user := registerUser(ctx, t, pool, "anna_k", "Anna", "Kovacs")
	sessions := session.NewPostgresStore(pool, time.Now)
	resets := reset.NewService(reset.NewPostgresStore(pool))

	adminLink, err := resets.StartReset(ctx, before.ID)
	if err != nil {
		t.Fatalf("StartReset admin: %v", err)
	}
	userLink, err := resets.StartReset(ctx, user.ID)
	if err != nil {
		t.Fatalf("StartReset user: %v", err)
	}
	// Created after StartReset, which ends sessions: both are live now.
	adminSession, err := sessions.Create(ctx, before.ID)
	if err != nil {
		t.Fatalf("Create admin session: %v", err)
	}
	userSession, err := sessions.Create(ctx, user.ID)
	if err != nil {
		t.Fatalf("Create user session: %v", err)
	}
	if _, err := sessions.Resolve(ctx, adminSession); err != nil {
		t.Fatalf("the admin session is not live before the reset: %v", err)
	}
	if status := checkLink(pool, adminLink); status != http.StatusNoContent {
		t.Fatalf("link before the reset: status %d, want 204", status)
	}

	out, err := runAdmin(ctx, cfg, AdminReset, newAdminPassword)
	if err != nil {
		t.Fatalf("admin reset: %v", err)
	}

	if !strings.Contains(out, "Admin password changed.") || strings.Contains(out, newAdminPassword) {
		t.Errorf("output = %q", out)
	}
	if strings.Contains(out, "Name:") || strings.Contains(out, "Login:") {
		t.Errorf("reset asked for more than a password: %q", out)
	}
	if _, err := sessions.Resolve(ctx, adminSession); !errors.Is(err, session.ErrNoSession) {
		t.Errorf("admin session after the reset: %v, want ErrNoSession", err)
	}
	if n := count(ctx, t, pool, `SELECT count(*) FROM sessions WHERE user_id = $1`, before.ID); n != 0 {
		t.Errorf("admin sessions = %d, want 0", n)
	}
	if status := checkLink(pool, adminLink); status != http.StatusNotFound {
		t.Errorf("admin link after the reset: status %d, want 404", status)
	}
	after := readAdmin(ctx, t, pool)
	assertPassword(t, newAdminPassword, after.Hash, true)
	assertPassword(t, adminPassword, after.Hash, false)
	c, err := sessions.CredentialByLogin(ctx, "boss_01")
	if err != nil || !c.Active {
		t.Errorf("admin login after the reset: active = %t, %v", c.Active, err)
	}
	after.Hash = before.Hash
	if after != before {
		t.Error("the reset changed more than the password")
	}

	if _, err := sessions.Resolve(ctx, userSession); err != nil {
		t.Errorf("another user's session ended: %v", err)
	}
	if err := resets.Check(ctx, userLink, "anna_k", "Anna", "Kovacs"); err != nil {
		t.Errorf("another user's reset: %v, want still open", err)
	}
}

func TestAdminResetRefusedIntegration(t *testing.T) {
	t.Parallel()
	ctx := testContext(t)

	t.Run("no admin", func(t *testing.T) {
		cfg, pool := adminDB(ctx, t)
		user := registerUser(ctx, t, pool, "anna_k", "Anna", "Kovacs")

		out, err := runAdmin(ctx, cfg, AdminReset, newAdminPassword)

		if !errors.Is(err, account.ErrNoAdmin) {
			t.Fatalf("error = %v, want ErrNoAdmin", err)
		}
		if out != "" {
			t.Errorf("output = %q, want no prompt", out)
		}
		// The write refuses too, should the admin vanish after the check.
		err = reset.NewPostgresStore(pool).SetAdminPassword(ctx, "$argon2id$v=19$m=19456,t=2,p=1$x$y")
		if !errors.Is(err, account.ErrNoAdmin) {
			t.Errorf("SetAdminPassword error = %v, want ErrNoAdmin", err)
		}
		var hash string
		if err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, user.ID).Scan(&hash); err != nil {
			t.Fatalf("reading the hash: %v", err)
		}
		assertPassword(t, userPassword, hash, true)
	})

	t.Run("invalid password changes nothing", func(t *testing.T) {
		cfg, pool := adminDB(ctx, t)
		createAdmin(ctx, t, cfg)
		before := readAdmin(ctx, t, pool)
		sessions := session.NewPostgresStore(pool, time.Now)
		token, err := sessions.Create(ctx, before.ID)
		if err != nil {
			t.Fatalf("Create session: %v", err)
		}

		_, err = runAdmin(ctx, cfg, AdminReset, "short")

		var verr account.ValidationError
		if !errors.As(err, &verr) || verr.Field != account.FieldPassword {
			t.Fatalf("error = %v, want a password ValidationError", err)
		}
		if after := readAdmin(ctx, t, pool); after != before {
			t.Error("the admin row changed")
		}
		if _, err := sessions.Resolve(ctx, token); err != nil {
			t.Errorf("session ended: %v", err)
		}
	})
}
