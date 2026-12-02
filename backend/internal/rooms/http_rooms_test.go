package rooms_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// Message texts of the handler tests. Each one is the text of a key in handoff
// section 5 of docs/design/rooms/handoff.md.
const (
	textNotCreator         = "Only the creator of this room can do this."
	textNotAvailable       = "This room is not available."
	textCreatorCannotLeave = "The creator cannot leave a room. Delete the room instead."
	textCannotRemove       = "The creator cannot be removed from the room."
	textRoomLimit          = "You have reached the limit of 20 rooms."
	textRoomFull           = "This room is full."
	textNameNotAccepted    = "The name was not accepted. Check it and try again."
	textServer             = "Something went wrong on our side. Try again."
	textLinkNotValid       = "This link is not valid."
	textInvalidRequest     = "The request was not valid."
	textTooMany            = "Too many attempts. Try again later."
)

// TestRoomRoutesRequireSessionAndOrigin checks the guard order of REQ-R033 for the
// data-changing room routes: the Origin check first, then the session.
func TestRoomRoutesRequireSessionAndOrigin(t *testing.T) {
	t.Parallel()
	routes := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"create room", http.MethodPost, "/api/v1/rooms", `{"name":"Trip"}`},
		{"rename room", http.MethodPatch, "/api/v1/rooms/7", `{"name":"Trip"}`},
		{"delete room", http.MethodDelete, "/api/v1/rooms/7", ""},
		{"leave room", http.MethodPost, "/api/v1/rooms/7/leave", ""},
		{"remove member", http.MethodDelete, "/api/v1/rooms/7/members/2", ""},
		{"create invitation", http.MethodPut, "/api/v1/rooms/7/invitation", ""},
		{"revoke invitation", http.MethodDelete, "/api/v1/rooms/7/invitation", ""},
	}
	for _, r := range routes {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			t.Run("a foreign Origin gets 403 origin_forbidden, even without a session (REQ-R033)", func(t *testing.T) {
				t.Parallel()
				env := newRouteEnv(t, nil)
				rec := env.send(call{method: r.method, path: r.path, body: r.body, origin: "https://evil.example"})
				assertResponse(t, rec, expect{status: http.StatusForbidden})
				if n := len(env.rooms.calls) + len(env.members.calls) + len(env.invitations.calls); n != 0 {
					t.Fatalf("service called %d times for a refused request", n)
				}
			})
			t.Run("no session gets 401 (REQ-R048)", func(t *testing.T) {
				t.Parallel()
				env := newRouteEnv(t, nil)
				rec := env.send(call{method: r.method, path: r.path, body: r.body, origin: allowedOrigin})
				assertResponse(t, rec, expect{status: http.StatusUnauthorized})
				if n := len(env.rooms.calls) + len(env.members.calls) + len(env.invitations.calls); n != 0 {
					t.Fatalf("service called %d times for an unauthenticated request", n)
				}
			})
		})
	}
}

func TestCreateRoom(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		call      call
		setup     func(t *testing.T, e *routeEnv)
		want      expect
		wantCalls int
	}{
		{
			name: "creates the room and answers 201 with the summary (REQ-R001, REQ-R071)",
			call: signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"Trip"}`),
			setup: func(t *testing.T, e *routeEnv) {
				e.rooms.create = func(_ context.Context, userID int64, name string) (rooms.RoomSummary, error) {
					if userID != userAlice || name != "Trip" {
						t.Errorf("Create got user %d and name %q", userID, name)
					}
					return rooms.RoomSummary{ID: 7, Name: "Trip", Role: rooms.RoleCreator, MemberCount: 1}, nil
				}
			},
			want:      expect{status: http.StatusCreated, json: `{"id":7,"name":"Trip","role":"creator","memberCount":1}`},
			wantCalls: 1,
		},
		{
			name: "an empty name gets 400 validation_failed (REQ-R020, REQ-R022)",
			call: signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"   "}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.create = func(context.Context, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, fmt.Errorf("creating room: %w", rooms.ErrNameEmpty)
				}
			},
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textNameNotAccepted},
			wantCalls: 1,
		},
		{
			name: "a name with a tab gets 400 validation_failed (REQ-R023)",
			call: signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"a\tb"}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.create = func(context.Context, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, fmt.Errorf("creating room: %w", rooms.ErrNameCharacters)
				}
			},
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textNameNotAccepted},
			wantCalls: 1,
		},
		{
			name: "a name over 50 characters gets 400 validation_failed (REQ-R020)",
			call: signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"x"}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.create = func(context.Context, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, fmt.Errorf("creating room: %w", rooms.ErrNameTooLong)
				}
			},
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textNameNotAccepted},
			wantCalls: 1,
		},
		{
			name: "the 21st room gets 409 room_limit_reached (REQ-R026)",
			call: signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"Trip"}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.create = func(context.Context, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, fmt.Errorf("creating room: %w", rooms.ErrRoomLimitReached)
				}
			},
			want:      expect{status: http.StatusConflict, code: "room_limit_reached", message: textRoomLimit},
			wantCalls: 1,
		},
		{
			name:      "malformed JSON gets 400 validation_failed and the service is not called",
			call:      signedIn(http.MethodPost, "/api/v1/rooms", `{"name":`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
		{
			name:      "trailing data after the object gets 400 validation_failed",
			call:      signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"Trip"} {}`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
		{
			name:      "a name that is not text gets 400 validation_failed",
			call:      signedIn(http.MethodPost, "/api/v1/rooms", `{"name":5}`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
		{
			name:      "an unknown field gets 400 validation_failed",
			call:      signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"Trip","role":"creator"}`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
		{
			name: "an unexpected failure gets 500 and no error text (REQ-R036)",
			call: signedIn(http.MethodPost, "/api/v1/rooms", `{"name":"Trip"}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.create = func(context.Context, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, errors.New("store exploded")
				}
			},
			want:      expect{status: http.StatusInternalServerError, code: "internal", message: textServer},
			wantCalls: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(tc.call)
			assertResponse(t, rec, tc.want)
			if len(env.rooms.calls) != tc.wantCalls {
				t.Fatalf("Create calls = %d, want %d", len(env.rooms.calls), tc.wantCalls)
			}
		})
	}
}

func TestListRooms(t *testing.T) {
	t.Parallel()
	t.Run("returns the rooms in the order the service gives, without re-sorting (REQ-R061)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.list = func(_ context.Context, userID int64) ([]rooms.RoomSummary, error) {
			if userID != userAlice {
				t.Errorf("List got user %d", userID)
			}
			return []rooms.RoomSummary{
				{ID: 3, Name: "Zeta", Role: rooms.RoleMember, MemberCount: 2},
				{ID: 1, Name: "Alpha", Role: rooms.RoleCreator, MemberCount: 1},
			}, nil
		}
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms", ""))
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{"rooms":[
			{"id":3,"name":"Zeta","role":"member","memberCount":2},
			{"id":1,"name":"Alpha","role":"creator","memberCount":1}]}`})
	})
	t.Run("an empty list is an empty JSON array (REQ-R062)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.list = func(context.Context, int64) ([]rooms.RoomSummary, error) { return nil, nil }
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms", ""))
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{"rooms":[]}`})
	})
	t.Run("needs no Origin header, as a read (REQ-R033)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.list = func(context.Context, int64) ([]rooms.RoomSummary, error) { return nil, nil }
		rec := env.send(call{method: http.MethodGet, path: "/api/v1/rooms", session: true})
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{"rooms":[]}`})
	})
	t.Run("no session gets 401 (REQ-R048)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		rec := env.send(call{method: http.MethodGet, path: "/api/v1/rooms"})
		assertResponse(t, rec, expect{status: http.StatusUnauthorized})
	})
}

func TestRoomPage(t *testing.T) {
	t.Parallel()
	expires := testNow.Add(rooms.InvitationLifetime)
	creatorRow := rooms.MemberView{UserID: userAlice, Login: "alice", Name: "Alice", Surname: "A", Role: rooms.RoleCreator}
	carolRow := rooms.MemberView{UserID: userCarol, Login: "carol", Name: "Carol", Surname: "C", Role: rooms.RoleMember}
	bobRow := rooms.MemberView{UserID: userBob, Login: "bob", Name: "Bob", Surname: "B", Role: rooms.RoleMember}

	t.Run("the creator sees the invitation status with its expiry (REQ-R055)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.page = func(_ context.Context, userID, roomID int64) (rooms.RoomPage, error) {
			if userID != userAlice || roomID != 7 {
				t.Errorf("Page got user %d and room %d", userID, roomID)
			}
			return rooms.RoomPage{
				ID: 7, Name: "Trip", Role: rooms.RoleCreator,
				Members:    []rooms.MemberView{creatorRow, bobRow},
				Invitation: &rooms.InvitationStatus{Active: true, ExpiresAt: &expires},
			}, nil
		}
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms/7", ""))
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{
			"id":7,"name":"Trip","role":"creator",
			"members":[
				{"userId":1,"login":"alice","name":"Alice","surname":"A","role":"creator"},
				{"userId":2,"login":"bob","name":"Bob","surname":"B","role":"member"}],
			"invitation":{"active":true,"expiresAt":"2026-12-07T12:00:00Z"}}`})
	})
	t.Run("the creator with no active link gets active false and expiresAt null", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.page = func(context.Context, int64, int64) (rooms.RoomPage, error) {
			return rooms.RoomPage{ID: 7, Name: "Trip", Role: rooms.RoleCreator,
				Members: []rooms.MemberView{creatorRow}, Invitation: &rooms.InvitationStatus{}}, nil
		}
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms/7", ""))
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{
			"id":7,"name":"Trip","role":"creator",
			"members":[{"userId":1,"login":"alice","name":"Alice","surname":"A","role":"creator"}],
			"invitation":{"active":false,"expiresAt":null}}`})
	})
	t.Run("a member gets no invitation field at all, not even null (ACCEPT-F6)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.page = func(context.Context, int64, int64) (rooms.RoomPage, error) {
			return rooms.RoomPage{ID: 7, Name: "Trip", Role: rooms.RoleMember,
				Members: []rooms.MemberView{creatorRow, bobRow}}, nil
		}
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms/7", ""))
		if strings.Contains(rec.Body.String(), "invitation") {
			t.Fatalf("member body has an invitation key: %s", rec.Body.String())
		}
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{
			"id":7,"name":"Trip","role":"member",
			"members":[
				{"userId":1,"login":"alice","name":"Alice","surname":"A","role":"creator"},
				{"userId":2,"login":"bob","name":"Bob","surname":"B","role":"member"}]}`})
	})
	t.Run("the member list keeps the order the service gives: no re-sort (REQ-R010)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		// By user ID, bob (2) comes before carol (3). The service's order puts carol first.
		env.rooms.page = func(context.Context, int64, int64) (rooms.RoomPage, error) {
			return rooms.RoomPage{ID: 7, Name: "Trip", Role: rooms.RoleMember,
				Members: []rooms.MemberView{creatorRow, carolRow, bobRow}}, nil
		}
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms/7", ""))
		assertResponse(t, rec, expect{status: http.StatusOK, json: `{
			"id":7,"name":"Trip","role":"member",
			"members":[
				{"userId":1,"login":"alice","name":"Alice","surname":"A","role":"creator"},
				{"userId":3,"login":"carol","name":"Carol","surname":"C","role":"member"},
				{"userId":2,"login":"bob","name":"Bob","surname":"B","role":"member"}]}`})
	})
	t.Run("a non-member, or a room that does not exist, gets 404 not_found (REQ-R033)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.rooms.page = func(context.Context, int64, int64) (rooms.RoomPage, error) {
			return rooms.RoomPage{}, fmt.Errorf("reading room: %w", rooms.ErrNotFound)
		}
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms/7", ""))
		assertResponse(t, rec, expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable})
	})
	t.Run("a non-integer id gets 400 validation_failed and the service is not called (REQ-R033)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms/abc", ""))
		assertResponse(t, rec, expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest})
		if len(env.rooms.calls) != 0 {
			t.Fatalf("service called for a bad id: %v", env.rooms.calls)
		}
	})
	t.Run("no session gets 401 (REQ-R048)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		rec := env.send(call{method: http.MethodGet, path: "/api/v1/rooms/7"})
		assertResponse(t, rec, expect{status: http.StatusUnauthorized})
	})
}

func TestRenameRoom(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		call      call
		setup     func(t *testing.T, e *routeEnv)
		want      expect
		wantCalls int
	}{
		{
			name: "the creator renames the room and gets 200 with the summary (REQ-R029, REQ-R071)",
			call: signedIn(http.MethodPatch, "/api/v1/rooms/7", `{"name":"Trip 2"}`),
			setup: func(t *testing.T, e *routeEnv) {
				e.rooms.rename = func(_ context.Context, userID, roomID int64, name string) (rooms.RoomSummary, error) {
					if userID != userAlice || roomID != 7 || name != "Trip 2" {
						t.Errorf("Rename got user %d, room %d, name %q", userID, roomID, name)
					}
					return rooms.RoomSummary{ID: 7, Name: "Trip 2", Role: rooms.RoleCreator, MemberCount: 3}, nil
				}
			},
			want:      expect{status: http.StatusOK, json: `{"id":7,"name":"Trip 2","role":"creator","memberCount":3}`},
			wantCalls: 1,
		},
		{
			name: "a member who is not the creator gets 403 not_creator (REQ-R029)",
			call: signedIn(http.MethodPatch, "/api/v1/rooms/7", `{"name":"Trip 2"}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.rename = func(context.Context, int64, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, rooms.ErrNotCreator
				}
			},
			want:      expect{status: http.StatusForbidden, code: "not_creator", message: textNotCreator},
			wantCalls: 1,
		},
		{
			name: "a room the user is not in gets 404 not_found",
			call: signedIn(http.MethodPatch, "/api/v1/rooms/7", `{"name":"Trip 2"}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.rename = func(context.Context, int64, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, rooms.ErrNotFound
				}
			},
			want:      expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable},
			wantCalls: 1,
		},
		{
			name: "an empty name gets 400 validation_failed (REQ-R020)",
			call: signedIn(http.MethodPatch, "/api/v1/rooms/7", `{"name":""}`),
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.rename = func(context.Context, int64, int64, string) (rooms.RoomSummary, error) {
					return rooms.RoomSummary{}, rooms.ErrNameEmpty
				}
			},
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textNameNotAccepted},
			wantCalls: 1,
		},
		{
			name:      "malformed JSON gets 400 and the service is not called",
			call:      signedIn(http.MethodPatch, "/api/v1/rooms/7", `[`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
		{
			name:      "a non-integer id gets 400 and the service is not called",
			call:      signedIn(http.MethodPatch, "/api/v1/rooms/x", `{"name":"Trip"}`),
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(tc.call)
			assertResponse(t, rec, tc.want)
			if len(env.rooms.calls) != tc.wantCalls {
				t.Fatalf("Rename calls = %d, want %d", len(env.rooms.calls), tc.wantCalls)
			}
		})
	}
}

func TestDeleteRoom(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		setup     func(t *testing.T, e *routeEnv)
		want      expect
		wantCalls int
	}{
		{
			name: "the creator deletes the room and gets 204 with no body (REQ-R030, REQ-R071)",
			setup: func(t *testing.T, e *routeEnv) {
				e.rooms.deleteRoom = func(_ context.Context, userID, roomID int64) error {
					if userID != userAlice || roomID != 7 {
						t.Errorf("Delete got user %d and room %d", userID, roomID)
					}
					return nil
				}
			},
			want:      expect{status: http.StatusNoContent},
			wantCalls: 1,
		},
		{
			name: "a member who is not the creator gets 403 not_creator (REQ-R030)",
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.deleteRoom = func(context.Context, int64, int64) error { return rooms.ErrNotCreator }
			},
			want:      expect{status: http.StatusForbidden, code: "not_creator", message: textNotCreator},
			wantCalls: 1,
		},
		{
			name: "a room the user is not in gets 404 not_found",
			setup: func(_ *testing.T, e *routeEnv) {
				e.rooms.deleteRoom = func(context.Context, int64, int64) error { return rooms.ErrNotFound }
			},
			want:      expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable},
			wantCalls: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(signedIn(http.MethodDelete, "/api/v1/rooms/7", ""))
			assertResponse(t, rec, tc.want)
			if len(env.rooms.calls) != tc.wantCalls {
				t.Fatalf("Delete calls = %d, want %d", len(env.rooms.calls), tc.wantCalls)
			}
		})
	}
}

func TestLeaveRoom(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		setup     func(t *testing.T, e *routeEnv)
		want      expect
		wantCalls int
	}{
		{
			name: "a member leaves and gets 204 (REQ-R027, REQ-R071)",
			setup: func(t *testing.T, e *routeEnv) {
				e.members.leave = func(_ context.Context, userID, roomID int64) error {
					if userID != userAlice || roomID != 7 {
						t.Errorf("Leave got user %d and room %d", userID, roomID)
					}
					return nil
				}
			},
			want:      expect{status: http.StatusNoContent},
			wantCalls: 1,
		},
		{
			name: "the creator gets 409 creator_cannot_leave (REQ-R028)",
			setup: func(_ *testing.T, e *routeEnv) {
				e.members.leave = func(context.Context, int64, int64) error { return rooms.ErrCreatorCannotLeave }
			},
			want:      expect{status: http.StatusConflict, code: "creator_cannot_leave", message: textCreatorCannotLeave},
			wantCalls: 1,
		},
		{
			name: "a room the user is not in gets 404 not_found",
			setup: func(_ *testing.T, e *routeEnv) {
				e.members.leave = func(context.Context, int64, int64) error { return rooms.ErrNotFound }
			},
			want:      expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable},
			wantCalls: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(signedIn(http.MethodPost, "/api/v1/rooms/7/leave", ""))
			assertResponse(t, rec, tc.want)
			if len(env.members.calls) != tc.wantCalls {
				t.Fatalf("Leave calls = %d, want %d", len(env.members.calls), tc.wantCalls)
			}
		})
	}
}

func TestRemoveMember(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		path      string
		setup     func(t *testing.T, e *routeEnv)
		want      expect
		wantCalls int
	}{
		{
			name: "the creator removes a member and gets 204 (REQ-R031, REQ-R052, REQ-R071)",
			path: "/api/v1/rooms/7/members/2",
			setup: func(t *testing.T, e *routeEnv) {
				e.members.remove = func(_ context.Context, userID, roomID, target int64) error {
					if userID != userAlice || roomID != 7 || target != userBob {
						t.Errorf("Remove got user %d, room %d, target %d", userID, roomID, target)
					}
					return nil
				}
			},
			want:      expect{status: http.StatusNoContent},
			wantCalls: 1,
		},
		{
			name: "a member who is not the creator gets 403 not_creator (REQ-R031)",
			path: "/api/v1/rooms/7/members/2",
			setup: func(_ *testing.T, e *routeEnv) {
				e.members.remove = func(context.Context, int64, int64, int64) error { return rooms.ErrNotCreator }
			},
			want:      expect{status: http.StatusForbidden, code: "not_creator", message: textNotCreator},
			wantCalls: 1,
		},
		{
			name: "the creator's own user ID gets 409 cannot_remove_creator (REQ-R072)",
			path: "/api/v1/rooms/7/members/1",
			setup: func(_ *testing.T, e *routeEnv) {
				e.members.remove = func(context.Context, int64, int64, int64) error { return rooms.ErrCannotRemoveCreator }
			},
			want:      expect{status: http.StatusConflict, code: "cannot_remove_creator", message: textCannotRemove},
			wantCalls: 1,
		},
		{
			name: "a target that is not an active member gets 404 not_found (REQ-R072)",
			path: "/api/v1/rooms/7/members/9",
			setup: func(_ *testing.T, e *routeEnv) {
				e.members.remove = func(context.Context, int64, int64, int64) error { return rooms.ErrNotFound }
			},
			want:      expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable},
			wantCalls: 1,
		},
		{
			name:      "a non-integer user ID gets 400 and the service is not called",
			path:      "/api/v1/rooms/7/members/bob",
			want:      expect{status: http.StatusBadRequest, code: "validation_failed", message: textInvalidRequest},
			wantCalls: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			if tc.setup != nil {
				tc.setup(t, env)
			}
			rec := env.send(signedIn(http.MethodDelete, tc.path, ""))
			assertResponse(t, rec, tc.want)
			if len(env.members.calls) != tc.wantCalls {
				t.Fatalf("Remove calls = %d, want %d", len(env.members.calls), tc.wantCalls)
			}
		})
	}
}

func TestCreateInvitation(t *testing.T) {
	t.Parallel()
	token := newTestToken(t, 0x42)
	expires := testNow.Add(rooms.InvitationLifetime)
	t.Run("the creator gets 201 with the link and its expiry, once (REQ-R014, REQ-R015, REQ-R071)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.invitations.create = func(_ context.Context, userID, roomID int64) (rooms.CreatedInvitation, error) {
			if userID != userAlice || roomID != 7 {
				t.Errorf("Create got user %d and room %d", userID, roomID)
			}
			return rooms.CreatedInvitation{URL: testBaseAddress + "#" + token, ExpiresAt: expires}, nil
		}
		rec := env.send(signedIn(http.MethodPut, "/api/v1/rooms/7/invitation", ""))
		assertResponse(t, rec, expect{status: http.StatusCreated, json: fmt.Sprintf(
			`{"url":%q,"expiresAt":"2026-12-07T12:00:00Z"}`, testBaseAddress+"#"+token)})
	})
	t.Run("a member who is not the creator gets 403 not_creator (REQ-R006)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.invitations.create = func(context.Context, int64, int64) (rooms.CreatedInvitation, error) {
			return rooms.CreatedInvitation{}, rooms.ErrNotCreator
		}
		rec := env.send(signedIn(http.MethodPut, "/api/v1/rooms/7/invitation", ""))
		assertResponse(t, rec, expect{status: http.StatusForbidden, code: "not_creator", message: textNotCreator})
	})
	t.Run("a room the user is not in gets 404 not_found", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.invitations.create = func(context.Context, int64, int64) (rooms.CreatedInvitation, error) {
			return rooms.CreatedInvitation{}, rooms.ErrNotFound
		}
		rec := env.send(signedIn(http.MethodPut, "/api/v1/rooms/7/invitation", ""))
		assertResponse(t, rec, expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable})
	})
}

func TestRevokeInvitation(t *testing.T) {
	t.Parallel()
	t.Run("the creator gets 204 with no body (REQ-R013, REQ-R071)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.invitations.revoke = func(_ context.Context, userID, roomID int64) error {
			if userID != userAlice || roomID != 7 {
				t.Errorf("Revoke got user %d and room %d", userID, roomID)
			}
			return nil
		}
		rec := env.send(signedIn(http.MethodDelete, "/api/v1/rooms/7/invitation", ""))
		assertResponse(t, rec, expect{status: http.StatusNoContent})
	})
	t.Run("a member who is not the creator gets 403 not_creator (REQ-R058)", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.invitations.revoke = func(context.Context, int64, int64) error { return rooms.ErrNotCreator }
		rec := env.send(signedIn(http.MethodDelete, "/api/v1/rooms/7/invitation", ""))
		assertResponse(t, rec, expect{status: http.StatusForbidden, code: "not_creator", message: textNotCreator})
	})
	t.Run("a room the user is not in gets 404 not_found", func(t *testing.T) {
		t.Parallel()
		env := newRouteEnv(t, nil)
		env.invitations.revoke = func(context.Context, int64, int64) error { return rooms.ErrNotFound }
		rec := env.send(signedIn(http.MethodDelete, "/api/v1/rooms/7/invitation", ""))
		assertResponse(t, rec, expect{status: http.StatusNotFound, code: "not_found", message: textNotAvailable})
	})
}

func TestRoomRoutesMethodNotAllowed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		method string
		path   string
		allow  string
	}{
		{"the rooms collection", http.MethodPut, "/api/v1/rooms", "GET, POST"},
		{"one room", http.MethodPut, "/api/v1/rooms/7", "GET, PATCH, DELETE"},
		{"the leave action", http.MethodGet, "/api/v1/rooms/7/leave", "POST"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := newRouteEnv(t, nil)
			rec := env.send(signedIn(tc.method, tc.path, ""))
			assertResponse(t, rec, expect{status: http.StatusMethodNotAllowed, code: "method_not_allowed", message: "method not allowed"})
			if got := rec.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow = %q, want %q", got, tc.allow)
			}
		})
	}
}

// TestServiceFailureIsLoggedAndNotShown checks that an unexpected failure is logged with its
// error, and that the error text does not reach the client.
func TestServiceFailureIsLoggedAndNotShown(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	env := newRouteEnv(t, logger)
	env.rooms.list = func(context.Context, int64) ([]rooms.RoomSummary, error) {
		return nil, errors.New("store exploded")
	}
	rec := env.send(signedIn(http.MethodGet, "/api/v1/rooms", ""))
	assertResponse(t, rec, expect{status: http.StatusInternalServerError, code: "internal", message: textServer})
	if strings.Contains(rec.Body.String(), "store exploded") {
		t.Fatalf("client body shows the error text: %s", rec.Body.String())
	}
	if !strings.Contains(buf.String(), "store exploded") {
		t.Fatalf("log does not carry the error: %s", buf.String())
	}
	if !strings.Contains(buf.String(), testRequestID) {
		t.Fatalf("log does not carry the request id: %s", buf.String())
	}
}

// TestMountPanicsOnMissingCollaborator checks that a wiring error is found at start,
// when the routes are mounted, and not at a request.
func TestMountPanicsOnMissingCollaborator(t *testing.T) {
	t.Parallel()
	guard := rooms.NewGuard((&fakeOrigin{}).middleware, session.NewGuard(&fakeResolver{}, fakeRefuser{}))
	full := func() rooms.Deps {
		return rooms.Deps{
			Rooms:       &stubRooms{},
			Members:     &stubMembers{},
			Invitations: &stubInvitations{},
			Joins:       &stubJoins{},
			JoinLimit:   &stubLimiter{},
			ClientAddr:  func(*http.Request) netip.Addr { return testClientAddr },
		}
	}
	tests := []struct {
		name  string
		clear func(d *rooms.Deps)
	}{
		{"the room actions", func(d *rooms.Deps) { d.Rooms = nil }},
		{"the membership actions", func(d *rooms.Deps) { d.Members = nil }},
		{"the invitation actions", func(d *rooms.Deps) { d.Invitations = nil }},
		{"the join actions", func(d *rooms.Deps) { d.Joins = nil }},
		{"the join limit", func(d *rooms.Deps) { d.JoinLimit = nil }},
		{"the client address function", func(d *rooms.Deps) { d.ClientAddr = nil }},
	}
	for _, tc := range tests {
		t.Run("panics without "+tc.name, func(t *testing.T) {
			t.Parallel()
			d := full()
			tc.clear(&d)
			defer func() {
				if recover() == nil {
					t.Fatal("Mount did not panic")
				}
			}()
			rooms.Mount(http.NewServeMux(), guard, d)
		})
	}
}
