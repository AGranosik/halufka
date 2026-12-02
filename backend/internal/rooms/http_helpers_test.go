package rooms_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// testRequestID is the request id every response of the handler tests carries.
// The error envelope copies it from the response header, as httpapi's middleware
// sets it.
const testRequestID = "req-test-1"

// testClientAddr is the client address that the fake client address function returns.
var testClientAddr = netip.MustParseAddr("192.0.2.10")

// errUnexpectedCall is returned by a stub method that the test did not set up.
// The handler maps it to 500, so the test fails on the status.
var errUnexpectedCall = errors.New("stub: unexpected call")

// stubRooms is the RoomActions of the handler tests. Each method records its
// name in calls, then runs its func field. A nil field returns errUnexpectedCall.
type stubRooms struct {
	calls      []string
	create     func(ctx context.Context, userID int64, name string) (rooms.RoomSummary, error)
	list       func(ctx context.Context, userID int64) ([]rooms.RoomSummary, error)
	page       func(ctx context.Context, userID, roomID int64) (rooms.RoomPage, error)
	rename     func(ctx context.Context, userID, roomID int64, name string) (rooms.RoomSummary, error)
	deleteRoom func(ctx context.Context, userID, roomID int64) error
}

func (s *stubRooms) Create(ctx context.Context, userID int64, name string) (rooms.RoomSummary, error) {
	s.calls = append(s.calls, "Create")
	if s.create == nil {
		return rooms.RoomSummary{}, errUnexpectedCall
	}
	return s.create(ctx, userID, name)
}

func (s *stubRooms) List(ctx context.Context, userID int64) ([]rooms.RoomSummary, error) {
	s.calls = append(s.calls, "List")
	if s.list == nil {
		return nil, errUnexpectedCall
	}
	return s.list(ctx, userID)
}

func (s *stubRooms) Page(ctx context.Context, userID, roomID int64) (rooms.RoomPage, error) {
	s.calls = append(s.calls, "Page")
	if s.page == nil {
		return rooms.RoomPage{}, errUnexpectedCall
	}
	return s.page(ctx, userID, roomID)
}

func (s *stubRooms) Rename(ctx context.Context, userID, roomID int64, name string) (rooms.RoomSummary, error) {
	s.calls = append(s.calls, "Rename")
	if s.rename == nil {
		return rooms.RoomSummary{}, errUnexpectedCall
	}
	return s.rename(ctx, userID, roomID, name)
}

func (s *stubRooms) Delete(ctx context.Context, userID, roomID int64) error {
	s.calls = append(s.calls, "Delete")
	if s.deleteRoom == nil {
		return errUnexpectedCall
	}
	return s.deleteRoom(ctx, userID, roomID)
}

// stubMembers is the MembershipActions of the handler tests.
type stubMembers struct {
	calls  []string
	leave  func(ctx context.Context, userID, roomID int64) error
	remove func(ctx context.Context, userID, roomID, targetUserID int64) error
}

func (s *stubMembers) Leave(ctx context.Context, userID, roomID int64) error {
	s.calls = append(s.calls, "Leave")
	if s.leave == nil {
		return errUnexpectedCall
	}
	return s.leave(ctx, userID, roomID)
}

func (s *stubMembers) Remove(ctx context.Context, userID, roomID, targetUserID int64) error {
	s.calls = append(s.calls, "Remove")
	if s.remove == nil {
		return errUnexpectedCall
	}
	return s.remove(ctx, userID, roomID, targetUserID)
}

// stubInvitations is the InvitationActions of the handler tests.
type stubInvitations struct {
	calls  []string
	create func(ctx context.Context, userID, roomID int64) (rooms.CreatedInvitation, error)
	revoke func(ctx context.Context, userID, roomID int64) error
}

func (s *stubInvitations) Create(ctx context.Context, userID, roomID int64) (rooms.CreatedInvitation, error) {
	s.calls = append(s.calls, "Create")
	if s.create == nil {
		return rooms.CreatedInvitation{}, errUnexpectedCall
	}
	return s.create(ctx, userID, roomID)
}

func (s *stubInvitations) Revoke(ctx context.Context, userID, roomID int64) error {
	s.calls = append(s.calls, "Revoke")
	if s.revoke == nil {
		return errUnexpectedCall
	}
	return s.revoke(ctx, userID, roomID)
}

// stubJoins is the JoinActions of the handler tests.
type stubJoins struct {
	calls []string
	check func(ctx context.Context, userID int64, token string) (rooms.LinkRoom, error)
	join  func(ctx context.Context, userID int64, token string) (rooms.JoinResult, error)
}

func (s *stubJoins) Check(ctx context.Context, userID int64, token string) (rooms.LinkRoom, error) {
	s.calls = append(s.calls, "Check")
	if s.check == nil {
		return rooms.LinkRoom{}, errUnexpectedCall
	}
	return s.check(ctx, userID, token)
}

func (s *stubJoins) Join(ctx context.Context, userID int64, token string) (rooms.JoinResult, error) {
	s.calls = append(s.calls, "Join")
	if s.join == nil {
		return rooms.JoinResult{}, errUnexpectedCall
	}
	return s.join(ctx, userID, token)
}

// stubLimiter is the JoinLimiter of the handler tests. It answers Check with
// allowed and retryAfter, and records the addresses of Check and RecordFailure.
type stubLimiter struct {
	allowed    bool
	retryAfter time.Duration
	checks     []netip.Addr
	failures   []netip.Addr
}

func (s *stubLimiter) Check(ip netip.Addr) (bool, time.Duration) {
	s.checks = append(s.checks, ip)
	return s.allowed, s.retryAfter
}

func (s *stubLimiter) RecordFailure(ip netip.Addr) {
	s.failures = append(s.failures, ip)
}

// routeEnv is the room routes mounted on stub services, behind the fake Origin
// check and the fake session guard.
type routeEnv struct {
	rooms       *stubRooms
	members     *stubMembers
	invitations *stubInvitations
	joins       *stubJoins
	limiter     *stubLimiter
	origin      *fakeOrigin
	// user is the signed-in user of every request that carries a session cookie.
	user session.User
	// clientAddr is the address the join limit counts. The mounted routes read it per request.
	clientAddr netip.Addr
	handler    http.Handler
}

// newRouteEnv mounts the room routes with stub services. logger may be nil.
func newRouteEnv(t *testing.T, logger *slog.Logger) *routeEnv {
	t.Helper()
	e := &routeEnv{
		rooms:       &stubRooms{},
		members:     &stubMembers{},
		invitations: &stubInvitations{},
		joins:       &stubJoins{},
		limiter:     &stubLimiter{allowed: true},
		origin:      &fakeOrigin{},
		user:        session.User{ID: userAlice, Login: fakeLogins[userAlice]},
		clientAddr:  testClientAddr,
	}
	e.handler = e.mount(t, e.joins, logger)
	return e
}

// mount builds the handler of the room routes over the env's stubs, with joins as
// the join service. The session user is userAlice for every request that carries a
// session cookie.
func (e *routeEnv) mount(t *testing.T, joins rooms.JoinActions, logger *slog.Logger) http.Handler {
	t.Helper()
	sessions := session.NewGuard(&fakeResolver{user: e.user}, fakeRefuser{})
	guard := rooms.NewGuard(e.origin.middleware, sessions)
	mux := http.NewServeMux()
	rooms.Mount(mux, guard, rooms.Deps{
		Rooms:       e.rooms,
		Members:     e.members,
		Invitations: e.invitations,
		Joins:       joins,
		JoinLimit:   e.limiter,
		ClientAddr:  func(*http.Request) netip.Addr { return e.clientAddr },
		Logger:      logger,
	})
	return withRequestID(mux)
}

// withRequestID sets the request id header that httpapi's middleware sets.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", testRequestID)
		next.ServeHTTP(w, r)
	})
}

// call describes one request to the room routes.
type call struct {
	method  string
	path    string
	body    string
	origin  string
	session bool
}

// signedIn returns a call from the allowed origin, with a session cookie.
func signedIn(method, path, body string) call {
	return call{method: method, path: path, body: body, origin: allowedOrigin, session: true}
}

// send runs c through the handler and returns the response.
func (e *routeEnv) send(c call) *httptest.ResponseRecorder {
	req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
	if c.origin != "" {
		req.Header.Set("Origin", c.origin)
	}
	if c.session {
		req.AddCookie(&http.Cookie{
			Name:     session.CookieName,
			Value:    "session-alice",
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

// expect is the response a test wants. A non-empty code means the error envelope.
// A non-empty json means the exact success body. A 204 means an empty body. With
// neither, only the status is checked, which is what the guard's refusals need.
type expect struct {
	status  int
	json    string
	code    string
	message string
}

// assertResponse fails the test unless rec matches want.
func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, want expect) {
	t.Helper()
	if rec.Code != want.status {
		t.Fatalf("status = %d, want %d; body %q", rec.Code, want.status, rec.Body.String())
	}
	switch {
	case want.code != "":
		assertEnvelope(t, rec, want.code, want.message)
	case want.json != "":
		assertJSON(t, rec, want.json)
	case want.status == http.StatusNoContent:
		if rec.Body.Len() != 0 {
			t.Fatalf("body = %q, want none", rec.Body.String())
		}
	}
}

// assertEnvelope checks the error envelope: code, message and the request id.
func assertEnvelope(t *testing.T, rec *httptest.ResponseRecorder, code, message string) {
	t.Helper()
	var body struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding error body %q: %v", rec.Body.String(), err)
	}
	if body.Error.Code != code {
		t.Fatalf("error code = %q, want %q", body.Error.Code, code)
	}
	if body.Error.Message != message {
		t.Fatalf("error message = %q, want %q", body.Error.Message, message)
	}
	if body.Error.RequestID != testRequestID {
		t.Fatalf("requestId = %q, want %q", body.Error.RequestID, testRequestID)
	}
}

// assertJSON checks that the body decodes to the same value as want. Key order and
// spacing do not matter; a missing or an extra key does.
func assertJSON(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	var got, wantValue any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding body %q: %v", rec.Body.String(), err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("decoding want %q: %v", want, err)
	}
	if !reflect.DeepEqual(got, wantValue) {
		t.Fatalf("body = %s, want %s", rec.Body.String(), want)
	}
}
