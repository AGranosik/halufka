//go:build integration

package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/password"
	"github.com/AGranosik/halufka/backend/internal/ratelimit"
	"github.com/AGranosik/halufka/backend/internal/reset"
	"github.com/AGranosik/halufka/backend/internal/session"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// TestAdminViewSaysWhetherAResetIsOpenOnRealStores covers AC-057 on the API
// side: resetOpen of the admin view follows the reset through every way it is
// opened and removed, and belongs to that user only.
func TestAdminViewSaysWhetherAResetIsOpenOnRealStores(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.NewPool(t, 5)
	migrator, err := db.NewMigrator(pool)
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	defer func() { _ = migrator.Close() }()
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}

	accounts := account.NewPostgresStore(pool)
	register := func(login, name, surname string) int64 {
		t.Helper()
		u, err := account.NewService(accounts).Register(ctx, account.Registration{
			Login: login, Password: "battery-staple-42", Name: name, Surname: surname,
		})
		if err != nil {
			t.Fatalf("Register %s: %v", login, err)
		}
		return u.ID
	}
	adminID := register("peter_h", "Peter", "Hall")
	if _, err := pool.Exec(ctx, `UPDATE users SET is_admin = true WHERE id = $1`, adminID); err != nil {
		t.Fatalf("making admin: %v", err)
	}
	userID := register("anna_k", "Anna", "Kovacs")
	bystanderID := register("lena_b", "Lena", "Brandt")

	sessions := session.NewPostgresStore(pool, time.Now)
	adminSession, err := sessions.Create(ctx, adminID)
	if err != nil {
		t.Fatalf("Create admin session: %v", err)
	}
	resetStore := reset.NewPostgresStore(pool)
	router := NewRouter(Deps{
		Pinger:     pool,
		Resolver:   sessions,
		AdminUsers: accounts,
		Resets:     reset.NewService(resetStore),
		Limiter:    ratelimit.New(ratelimit.NewPostgresStore(pool), ratelimit.SystemClock{}),
	})

	userPath := func(id int64) string { return listTarget + "/" + strconv.FormatInt(id, 10) }
	assertResetOpen := func(step string, id int64, want bool) {
		t.Helper()
		rec := serve(router, newAdminRequest(userPath(id), adminSession))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: view status = %d, want 200; body %q", step, rec.Code, rec.Body.String())
		}
		var body struct {
			User struct {
				ResetOpen *bool `json:"resetOpen"`
			} `json:"user"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: decode: %v", step, err)
		}
		if body.User.ResetOpen == nil || *body.User.ResetOpen != want {
			t.Errorf("%s: view = %s, want resetOpen %t", step, strings.TrimSpace(rec.Body.String()), want)
		}
	}
	send := func(method, target, cookie, body string, wantStatus int) []byte {
		t.Helper()
		rec := serve(router, resetRequest(method, target, cookie, body, true))
		if rec.Code != wantStatus {
			t.Fatalf("%s %s: status = %d, want %d; body %q", method, target, rec.Code, wantStatus, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	// start opens a reset and returns the token of its one-time link.
	start := func(id int64) string {
		t.Helper()
		var link resetLinkBody
		raw := send(http.MethodPost, userPath(id)+"/password-reset", adminSession, "", http.StatusOK)
		if err := json.Unmarshal(raw, &link); err != nil {
			t.Fatalf("decode reset link: %v", err)
		}
		_, token, found := strings.Cut(link.ResetLink, "#")
		if !found || token == "" {
			t.Fatal("reset link carries no token")
		}
		return token
	}

	assertResetOpen("no reset", userID, false)

	start(userID)
	assertResetOpen("after start", userID, true)
	assertResetOpen("another user during the reset", bystanderID, false)

	send(http.MethodDelete, userPath(userID)+"/password-reset", adminSession, "", http.StatusNoContent)
	assertResetOpen("after cancel", userID, false)

	start(userID)
	token := start(userID)
	assertResetOpen("after a replacing start", userID, true)

	// The token is base64url text, so it needs no JSON escaping.
	completion := `{"token":"` + token + `","login":"anna_k","name":"Anna","surname":"Kovacs","password":"correct-horse-77"}`
	send(http.MethodPost, resetCompletePath, "", completion, http.StatusNoContent)
	assertResetOpen("after completion", userID, false)

	start(userID)
	assertResetOpen("before delete", userID, true)
	send(http.MethodDelete, userPath(userID), adminSession, "", http.StatusNoContent)
	assertResetOpen("after delete", userID, false)

	// The admin script's reset removes the admin's own open reset (REQ-015).
	// Starting a reset and the script both end the admin's sessions, so a new
	// one reads the view after each.
	logInAdmin := func() {
		t.Helper()
		if adminSession, err = sessions.Create(ctx, adminID); err != nil {
			t.Fatalf("Create admin session: %v", err)
		}
	}
	start(adminID)
	logInAdmin()
	assertResetOpen("admin with an open reset", adminID, true)
	hash, err := password.Hash("script-written-pass-9")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if err := resetStore.SetAdminPassword(ctx, hash); err != nil {
		t.Fatalf("SetAdminPassword: %v", err)
	}
	logInAdmin()
	assertResetOpen("after the admin script reset", adminID, false)
}
