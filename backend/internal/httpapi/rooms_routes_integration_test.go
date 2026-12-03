//go:build integration

package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/account"
	"github.com/AGranosik/halufka/backend/internal/db"
	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
	"github.com/AGranosik/halufka/backend/internal/testutil/dbtest"
)

// TestRoomRoutesThroughTheRouterOnARealDatabase covers the wiring of the room routes
// (REQ-R033, REQ-R048): the real router, the real room store and the real session store
// serve a signed-in user's room list and create, and refuse the same requests without a
// session or from another origin.
func TestRoomRoutesThroughTheRouterOnARealDatabase(t *testing.T) {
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

	user, err := account.NewService(account.NewPostgresStore(pool)).Register(ctx, account.Registration{
		Login: "anna_k", Password: "battery-staple-42", Name: "Anna", Surname: "Kovacs",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	sessions := session.NewPostgresStore(pool, time.Now)
	token, err := sessions.Create(ctx, user.ID)
	if err != nil {
		t.Fatalf("Create session: %v", err)
	}
	router := NewRouter(Deps{
		Pinger:            pool,
		Resolver:          sessions,
		RoomStore:         rooms.NewPostgresStore(pool),
		JoinLimiter:       rooms.NewMemoryJoinLimiter(time.Now),
		InvitationBaseURL: "https://localhost:3443",
	})

	t.Run("an empty room list is served to a signed-in user", func(t *testing.T) {
		t.Parallel()
		// This subtest runs in parallel with the one that creates "Trip" for anna_k, so it
		// signs in its own user, who has no rooms.
		ben, err := account.NewService(account.NewPostgresStore(pool)).Register(ctx, account.Registration{
			Login: "ben_m", Password: "battery-staple-42", Name: "Ben", Surname: "Marek",
		})
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
		benToken, err := sessions.Create(ctx, ben.ID)
		if err != nil {
			t.Fatalf("Create session: %v", err)
		}
		rec := serve(router, newRoomsRequest(http.MethodGet, "/api/v1/rooms", "", benToken, ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body %q", rec.Code, rec.Body.String())
		}
		var body struct {
			Rooms []json.RawMessage `json:"rooms"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decoding body %q: %v", rec.Body.String(), err)
		}
		if body.Rooms == nil || len(body.Rooms) != 0 {
			t.Fatalf("rooms = %v, want an empty list", body.Rooms)
		}
	})

	t.Run("a room created by a signed-in user is stored and its page is served", func(t *testing.T) {
		t.Parallel()
		rec := serve(router, newRoomsRequest(http.MethodPost, "/api/v1/rooms", `{"name":"Trip"}`, token, testOrigin))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create status = %d, want 201; body %q", rec.Code, rec.Body.String())
		}
		var created struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatalf("decoding body %q: %v", rec.Body.String(), err)
		}
		if created.Name != "Trip" || created.ID == 0 {
			t.Fatalf("created = %+v, want the room named Trip with an ID", created)
		}
		page := serve(router, newRoomsRequest(http.MethodGet, "/api/v1/rooms/"+strconv.FormatInt(created.ID, 10), "", token, ""))
		if page.Code != http.StatusOK {
			t.Fatalf("room page status = %d, want 200; body %q", page.Code, page.Body.String())
		}
	})

	t.Run("without a session the room list is 401, and a create from another origin is 403", func(t *testing.T) {
		t.Parallel()
		if rec := serve(router, newRoomsRequest(http.MethodGet, "/api/v1/rooms", "", "", "")); rec.Code != http.StatusUnauthorized {
			t.Fatalf("list without a session: status = %d, want 401", rec.Code)
		}
		if rec := serve(router, newRoomsRequest(http.MethodPost, "/api/v1/rooms", `{"name":"Trip"}`, token, "https://evil.test")); rec.Code != http.StatusForbidden {
			t.Fatalf("create from another origin: status = %d, want 403", rec.Code)
		}
	})
}
