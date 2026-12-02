package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// listingStore is a rooms.Store whose transaction lists one room for any user. Only
// ListRooms is set on its transaction, so a route that reaches another store method
// fails the test with a panic, which the recoverer turns into a 500.
type listingStore struct{}

func (listingStore) InTx(_ context.Context, fn func(rooms.Tx) error) error {
	return fn(listingTx{})
}

// listingTx answers ListRooms and nothing else.
type listingTx struct {
	rooms.Tx
}

func (listingTx) ListRooms(context.Context, int64) ([]rooms.RoomSummary, error) {
	return []rooms.RoomSummary{{ID: 7, Name: "Trip", Role: rooms.RoleCreator, MemberCount: 1}}, nil
}

// roomsRouter is the real router with the room routes mounted over listingStore.
func roomsRouter() http.Handler {
	res := &fakeResolver{users: map[string]session.User{
		memberToken: {ID: 2, Login: loginUser, Name: "Anna", Surname: "Kovacs"},
	}}
	return NewRouter(Deps{
		Pinger:            okPinger(),
		Resolver:          res,
		RoomStore:         listingStore{},
		JoinLimiter:       rooms.NewMemoryJoinLimiter(time.Now),
		InvitationBaseURL: "https://localhost:3443",
	})
}

// newRoomsRequest builds a request from the test peer, with the session cookie when token
// is not empty, and the Origin header when origin is not empty.
func newRoomsRequest(method, target, body, token, origin string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Host = testHost
	req.RemoteAddr = testPeer
	if token != "" {
		req.Header.Set("Cookie", session.CookieName+"="+token)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	return req
}

// TestRoomRoutesAreServedWithTheSessionGuard covers REQ-R033 and REQ-R048 at the router:
// a signed-in list request is served (200), and an unauthenticated one is refused with
// 401, not 404, because the room routes are mounted.
func TestRoomRoutesAreServedWithTheSessionGuard(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		token   string
		origin  string
		status  int
		code    string
		contain string
	}{
		{name: "list rooms with a session", method: http.MethodGet, target: "/api/v1/rooms", token: memberToken, status: http.StatusOK, contain: `"name":"Trip"`},
		{name: "list rooms without a session is 401", method: http.MethodGet, target: "/api/v1/rooms", status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "create room from another origin is 403 before the session check", method: http.MethodPost, target: "/api/v1/rooms", body: `{"name":"Trip"}`, origin: "https://evil.test", status: http.StatusForbidden, code: "origin_forbidden"},
		{name: "create room from the own origin without a session is 401", method: http.MethodPost, target: "/api/v1/rooms", body: `{"name":"Trip"}`, origin: testOrigin, status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "join check without a session is 401, not 404", method: http.MethodPost, target: "/api/v1/invitations/check", body: `{"token":"x"}`, origin: testOrigin, status: http.StatusUnauthorized, code: "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(roomsRouter(), newRoomsRequest(tt.method, tt.target, tt.body, tt.token, tt.origin))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				if e := decodeEnvelope(t, rec); e.Error.Code != tt.code {
					t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
				}
			}
			if tt.contain != "" && !strings.Contains(rec.Body.String(), tt.contain) {
				t.Fatalf("body %q does not contain %q", rec.Body.String(), tt.contain)
			}
		})
	}
}

// TestRoomListBodyIsTheRoomsList checks the body of R2 through the router.
func TestRoomListBodyIsTheRoomsList(t *testing.T) {
	t.Parallel()
	rec := serve(roomsRouter(), newRoomsRequest(http.MethodGet, "/api/v1/rooms", "", memberToken, ""))
	var body struct {
		Rooms []struct {
			ID          int64  `json:"id"`
			Name        string `json:"name"`
			Role        string `json:"role"`
			MemberCount int    `json:"memberCount"`
		} `json:"rooms"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding body %q: %v", rec.Body.String(), err)
	}
	if len(body.Rooms) != 1 || body.Rooms[0].ID != 7 || body.Rooms[0].Name != "Trip" || body.Rooms[0].Role != "creator" || body.Rooms[0].MemberCount != 1 {
		t.Fatalf("rooms = %+v, want one creator room 7 named Trip with 1 member", body.Rooms)
	}
}
