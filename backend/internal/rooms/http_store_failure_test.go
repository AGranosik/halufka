package rooms_test

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// errSerialization is a database failure as the store passes it up: a serialization
// failure with its SQL text. The client must never see that text (REQ-R036). The
// request fails with the generic 500 and is not retried (spec section 7.2).
var errSerialization = errors.New("committing transaction: ERROR: could not serialize access due to concurrent update (SQLSTATE 40001)")

// failingStore is a rooms.Store whose every transaction fails with err before fn runs.
// It counts the transactions, so a retry shows as a second one.
type failingStore struct {
	err   error
	calls int
}

// InTx counts the transaction and fails it.
func (s *failingStore) InTx(_ context.Context, _ func(rooms.Tx) error) error {
	s.calls++
	return s.err
}

// newRouteEnvOver mounts the room routes over the real services on store, behind the
// fake Origin check and a session that resolves to userAlice.
func newRouteEnvOver(t *testing.T, store rooms.Store) *routeEnv {
	t.Helper()
	clock := &fakeClock{now: testNow}
	e := &routeEnv{
		limiter:    &stubLimiter{allowed: true},
		origin:     &fakeOrigin{},
		user:       session.User{ID: userAlice, Login: fakeLogins[userAlice]},
		clientAddr: netip.MustParseAddr("192.0.2.10"),
	}
	sessions := session.NewGuard(&fakeResolver{user: e.user}, fakeRefuser{})
	mux := http.NewServeMux()
	rooms.Mount(mux, rooms.NewGuard(e.origin.middleware, sessions), rooms.Deps{
		Rooms:       rooms.NewRoomService(store, clock.Now),
		Members:     rooms.NewMembershipService(store, clock.Now),
		Invitations: rooms.NewInvitationService(store, clock.Now, rand.Reader, testBaseAddress),
		Joins:       rooms.NewJoinService(store, clock.Now),
		JoinLimit:   e.limiter,
		ClientAddr:  func(*http.Request) netip.Addr { return e.clientAddr },
	})
	e.handler = withRequestID(mux)
	return e
}

// TestStoreFailureIsGeneric500WithoutRetry covers REQ-R036 and the decision that a
// serialization failure is not retried: a store error reaches the handler as the
// generic 500 with the internal code, the response does not carry the store's text,
// and the store sees one transaction per request.
func TestStoreFailureIsGeneric500WithoutRetry(t *testing.T) {
	t.Parallel()
	validToken := newTestToken(t, 0x44)
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "list rooms (R2)", method: http.MethodGet, path: "/api/v1/rooms"},
		{name: "room page (R3)", method: http.MethodGet, path: "/api/v1/rooms/7"},
		{name: "create room (R1)", method: http.MethodPost, path: "/api/v1/rooms", body: `{"name":"Trip"}`},
		{name: "create invitation (R8)", method: http.MethodPut, path: "/api/v1/rooms/7/invitation"},
		{name: "join through a link (R11)", method: http.MethodPost, path: "/api/v1/invitations/join", body: `{"token":"` + validToken + `"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := &failingStore{err: errSerialization}
			e := newRouteEnvOver(t, store)

			rec := e.send(signedIn(tt.method, tt.path, tt.body))

			assertResponse(t, rec, expect{status: http.StatusInternalServerError, code: "internal", message: textServer})
			for _, leak := range []string{"serialize", "SQLSTATE", "40001"} {
				if strings.Contains(rec.Body.String(), leak) {
					t.Fatalf("response body %q carries the store error text %q", rec.Body.String(), leak)
				}
			}
			if store.calls != 1 {
				t.Fatalf("store transactions = %d, want 1 (a failed transaction is not retried)", store.calls)
			}
		})
	}
}
