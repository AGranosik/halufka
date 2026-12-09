package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/rooms"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// fakeEvents is the event action set of the route tests. Every action returns err, and
// each call is recorded, so that a test checks the path values that reached the action.
// Like the service, a write refused for its membership or its creator check returns err
// before it reads the body (REQ-E076); bodyRead records whether a write read its body.
// football makes every returned event a football match, and draw and result are the latest draw
// and the current result that the page returns. createIn, editIn and drawIn keep the last input
// that a write read.
type fakeEvents struct {
	err           error
	joined        bool
	viewerRemoved bool
	football      bool
	draw          *events.Draw
	result        *events.Result
	calls         []string
	bodyRead      bool
	createIn      events.CreateInput
	editIn        events.EditInput
	drawIn        events.DrawInput
}

func (f *fakeEvents) record(format string, args ...any) {
	f.calls = append(f.calls, fmt.Sprintf(format, args...))
}

// gatedBeforeBody reports whether err is a membership, creator or type refusal, which the
// service gives before it reads the body (REQ-E076, REQ-T055).
func gatedBeforeBody(err error) bool {
	return errors.Is(err, events.ErrNotFound) || errors.Is(err, events.ErrNotCreator) || errors.Is(err, events.ErrNotFootballMatch)
}

// sampleEvent is the event that the fake returns.
func sampleEvent() events.Event {
	return events.Event{
		ID: 7, RoomID: 5, Name: "Party", MaximumUsers: 4, ParticipantCount: 1,
		StartsAt: time.Date(2026, 12, 7, 14, 30, 0, 0, time.FixedZone("CET", 3600)),
	}
}

// event is the event that the fake returns: sampleEvent, as a football match with team size
// 4 when football is set.
func (f *fakeEvents) event() events.Event {
	e := sampleEvent()
	if f.football {
		e.Type, e.TeamSize = events.TypeFootballMatch, 4
	}
	return e
}

// sampleDraw is a draw of the fake: drawn at a time with a fraction of a second and an
// offset, team A with two members and team B with none.
func sampleDraw() *events.Draw {
	return &events.Draw{
		ID:      12,
		DrawnAt: time.Date(2026, 12, 7, 15, 4, 5, 987654321, time.FixedZone("CET", 3600)),
		TeamA: []events.DrawMember{
			{UserID: 2, Login: loginUser, Name: "Anna", Surname: "Kovacs", InEvent: true},
			{UserID: 9, Login: "bob_01", Name: "Bob", Surname: "Lee", InEvent: false},
		},
	}
}

func (f *fakeEvents) CreateFrom(_ context.Context, userID, roomID int64, read func() (events.CreateInput, error)) (events.Event, error) {
	if gatedBeforeBody(f.err) {
		return events.Event{}, f.err
	}
	f.bodyRead = true
	in, err := read()
	if err != nil {
		return events.Event{}, err
	}
	f.createIn = in
	f.record("create user=%d room=%d name=%s", userID, roomID, in.Name)
	if f.err != nil {
		return events.Event{}, f.err
	}
	return f.event(), nil
}

func (f *fakeEvents) List(_ context.Context, userID, roomID int64) ([]events.Event, error) {
	f.record("list user=%d room=%d", userID, roomID)
	if f.err != nil {
		return nil, f.err
	}
	return []events.Event{f.event()}, nil
}

func (f *fakeEvents) Page(_ context.Context, userID, roomID, eventID int64) (events.EventPage, error) {
	f.record("page user=%d room=%d event=%d", userID, roomID, eventID)
	if f.err != nil {
		return events.EventPage{}, f.err
	}
	return events.EventPage{
		Event: f.event(), IsCreator: true, IsParticipant: true, ViewerRemoved: f.viewerRemoved,
		Participants: []events.Participant{{UserID: userID, Login: loginUser, Name: "Anna", Surname: "Kovacs", Role: events.RoleCreator}},
		LatestDraw:   f.draw,
		Result:       f.result,
	}, nil
}

func (f *fakeEvents) EditFrom(_ context.Context, userID, roomID, eventID int64, read func() (events.EditInput, error)) (events.Event, error) {
	if gatedBeforeBody(f.err) {
		return events.Event{}, f.err
	}
	f.bodyRead = true
	in, err := read()
	if err != nil {
		return events.Event{}, err
	}
	f.editIn = in
	f.record("edit user=%d room=%d event=%d", userID, roomID, eventID)
	if f.err != nil {
		return events.Event{}, f.err
	}
	return f.event(), nil
}

func (f *fakeEvents) Delete(_ context.Context, userID, roomID, eventID int64) error {
	f.record("delete user=%d room=%d event=%d", userID, roomID, eventID)
	return f.err
}

func (f *fakeEvents) Join(_ context.Context, userID, roomID, eventID int64) (events.JoinResult, error) {
	f.record("join user=%d room=%d event=%d", userID, roomID, eventID)
	if f.err != nil {
		return events.JoinResult{}, f.err
	}
	return events.JoinResult{EventID: eventID, Name: "Party", Joined: f.joined}, nil
}

func (f *fakeEvents) Leave(_ context.Context, userID, roomID, eventID int64) error {
	f.record("leave user=%d room=%d event=%d", userID, roomID, eventID)
	return f.err
}

func (f *fakeEvents) Remove(_ context.Context, userID, roomID, eventID, targetUserID int64) error {
	f.record("remove user=%d room=%d event=%d target=%d", userID, roomID, eventID, targetUserID)
	return f.err
}

func (f *fakeEvents) DrawFrom(_ context.Context, userID, roomID, eventID int64, read func() (events.DrawInput, error)) (events.Draw, error) {
	if gatedBeforeBody(f.err) {
		return events.Draw{}, f.err
	}
	f.bodyRead = true
	in, err := read()
	if err != nil {
		return events.Draw{}, err
	}
	f.drawIn = in
	f.record("draw user=%d room=%d event=%d users=%v", userID, roomID, eventID, in.UserIDs)
	if f.err != nil {
		return events.Draw{}, f.err
	}
	return *sampleDraw(), nil
}

var _ eventActions = (*fakeEvents)(nil)

// eventSession is the user of the event route tests. Its token is eventToken.
const (
	eventToken = "event-token"
	eventUser  = int64(2)
)

// eventGuard is the guard of the event routes in the tests: the Origin check of the auth
// routes and the session of eventToken.
func eventGuard() rooms.Guard {
	res := &fakeResolver{users: map[string]session.User{
		eventToken: {ID: eventUser, Login: loginUser, Name: "Anna", Surname: "Kovacs"},
	}}
	origin := func(next http.Handler) http.Handler {
		return requireSameOrigin(netip.Addr{}, next)
	}
	return rooms.NewGuard(origin, session.NewGuard(res, authRefuser{logger: slog.New(slog.DiscardHandler)}))
}

// eventRouter is a mux with the event routes mounted over actions.
func eventRouter(actions eventActions) http.Handler {
	mux := http.NewServeMux()
	mountEventRoutes(mux, eventGuard(), actions, slog.New(slog.DiscardHandler))
	return requestID(mux)
}

// eventRequest builds a request from the test peer, with the session of eventToken and the own Origin.
func eventRequest(method, target, body string) *http.Request {
	return newRoomsRequest(method, target, body, eventToken, testOrigin)
}

// eventErrorFor is the error that a route test expects from a refusal.
func eventErrorFor(code string) error {
	switch code {
	case "not_found":
		return events.ErrNotFound
	case "not_creator":
		return events.ErrNotCreator
	case "event_full":
		return events.ErrEventFull
	case "event_passed":
		return events.ErrEventPassed
	case "creator_cannot_leave":
		return events.ErrCreatorCannotLeave
	case "cannot_remove_creator":
		return events.ErrCannotRemoveCreator
	case "max_below_participants":
		return events.ErrMaxBelowParticipants
	case "not_football_match":
		return events.ErrNotFootballMatch
	case "selected_not_participant":
		return events.ErrSelectedNotParticipant
	case "validation_failed":
		return events.ErrValidation
	}
	return errors.New("route test: an unexpected internal failure")
}

func TestEventRoutesStatusesAndBodies(t *testing.T) {
	t.Parallel()
	const room = "/api/v1/rooms/5/events"
	const event = room + "/7"
	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		joined  bool
		removed bool
		fail    string
		status  int
		code    string
		message string
		contain string
		calls   []string
	}{
		{name: "create answers 201 with the event", method: http.MethodPost, target: room,
			body: `{"name":"Party","startsAt":"2026-12-07T14:30:00+01:00","maximumUsers":4}`, status: http.StatusCreated,
			contain: `"startsAt":"2026-12-07T13:30:00Z"`, calls: []string{"create user=2 room=5 name=Party"}},
		{name: "create with an unknown field is validation_failed", method: http.MethodPost, target: room,
			body: `{"name":"Party","startsAt":"x","maximumUsers":4,"creator":1}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create with a malformed body is validation_failed", method: http.MethodPost, target: room,
			body: `{"name":`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create refused by the service is validation_failed", method: http.MethodPost, target: room,
			body: `{"name":"Party","startsAt":"x","maximumUsers":1}`, fail: "validation_failed", status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create by a non-member is not_found", method: http.MethodPost, target: room,
			body: `{"name":"Party","startsAt":"x","maximumUsers":4}`, fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "a non-member's create with a wrong-typed body is not_found", method: http.MethodPost, target: room,
			body: `{"name":"Party","startsAt":"2026-12-07T14:30:00+01:00","maximumUsers":"5"}`, fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "a member's create with a wrong-typed body is validation_failed", method: http.MethodPost, target: room,
			body: `{"name":"Party","startsAt":"2026-12-07T14:30:00+01:00","maximumUsers":"5"}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a non-integer room is validation_failed", method: http.MethodPost, target: "/api/v1/rooms/abc/events",
			body: `{}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "list answers 200 with the events", method: http.MethodGet, target: room, status: http.StatusOK,
			contain: `{"events":[{"id":7,"name":"Party","startsAt":"2026-12-07T13:30:00Z","maximumUsers":4,"participantCount":1,"type":null,"teamSize":null}]}`,
			calls:   []string{"list user=2 room=5"}},
		{name: "list by a non-member is not_found", method: http.MethodGet, target: room, fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "the page answers 200 with the flags and the participants", method: http.MethodGet, target: event, status: http.StatusOK,
			contain: `"isCreator":true,"isParticipant":true,"viewerRemoved":false,"participants":[{"userId":2,"login":"alice_01","name":"Anna","surname":"Kovacs","isCreator":true}]`,
			calls:   []string{"page user=2 room=5 event=7"}},
		{name: "the page of a removed caller answers viewerRemoved true (REQ-E021)", method: http.MethodGet, target: event, removed: true, status: http.StatusOK,
			contain: `"isParticipant":true,"viewerRemoved":true,"participants":`, calls: []string{"page user=2 room=5 event=7"}},
		{name: "a deleted page is not_found", method: http.MethodGet, target: event, fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "edit answers 200 with the event", method: http.MethodPatch, target: event, body: `{"maximumUsers":6}`,
			status: http.StatusOK, contain: `"id":7`, calls: []string{"edit user=2 room=5 event=7"}},
		{name: "edit by a member is not_creator", method: http.MethodPatch, target: event, body: `{"maximumUsers":6}`,
			fail: "not_creator", status: http.StatusForbidden, code: "not_creator"},
		{name: "edit below the seats is max_below_participants", method: http.MethodPatch, target: event, body: `{"maximumUsers":2}`,
			fail: "max_below_participants", status: http.StatusConflict, code: "max_below_participants"},
		{name: "edit with an unknown field is validation_failed", method: http.MethodPatch, target: event, body: `{"owner":2}`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a creator's edit with a wrong-typed body is validation_failed", method: http.MethodPatch, target: event, body: `{"maximumUsers":"1"}`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a non-creator's edit with a wrong-typed body is not_creator", method: http.MethodPatch, target: event, body: `{"maximumUsers":"1"}`,
			fail: "not_creator", status: http.StatusForbidden, code: "not_creator"},
		{name: "delete answers 204", method: http.MethodDelete, target: event, status: http.StatusNoContent,
			calls: []string{"delete user=2 room=5 event=7"}},
		{name: "delete by a member is not_creator", method: http.MethodDelete, target: event, fail: "not_creator", status: http.StatusForbidden, code: "not_creator"},
		{name: "join answers 200 with joined true", method: http.MethodPost, target: event + "/join", joined: true, status: http.StatusOK,
			contain: `{"eventId":7,"name":"Party","joined":true}`, calls: []string{"join user=2 room=5 event=7"}},
		{name: "join of a current participant answers 200 with joined false", method: http.MethodPost, target: event + "/join", joined: false,
			status: http.StatusOK, contain: `"joined":false`},
		{name: "join to a full event is event_full with the approved text", method: http.MethodPost, target: event + "/join", fail: "event_full",
			status: http.StatusConflict, code: "event_full", message: "This event is full."},
		{name: "join after the time is event_passed", method: http.MethodPost, target: event + "/join", fail: "event_passed", status: http.StatusConflict, code: "event_passed"},
		{name: "leave answers 204", method: http.MethodPost, target: event + "/leave", status: http.StatusNoContent, calls: []string{"leave user=2 room=5 event=7"}},
		{name: "the creator's leave is creator_cannot_leave", method: http.MethodPost, target: event + "/leave", fail: "creator_cannot_leave",
			status: http.StatusConflict, code: "creator_cannot_leave"},
		{name: "remove answers 204 with the target", method: http.MethodDelete, target: event + "/participants/9", status: http.StatusNoContent,
			calls: []string{"remove user=2 room=5 event=7 target=9"}},
		{name: "remove of the creator is cannot_remove_creator", method: http.MethodDelete, target: event + "/participants/2", fail: "cannot_remove_creator",
			status: http.StatusConflict, code: "cannot_remove_creator"},
		{name: "remove of a non-participant is not_found", method: http.MethodDelete, target: event + "/participants/9", fail: "not_found",
			status: http.StatusNotFound, code: "not_found"},
		{name: "an unexpected failure is the generic 500", method: http.MethodPost, target: room, body: `{"name":"x","startsAt":"x","maximumUsers":4}`,
			fail: "internal", status: http.StatusInternalServerError, code: "internal"},
		{name: "a method no event route accepts is 405", method: http.MethodPut, target: room, status: http.StatusMethodNotAllowed, code: "method_not_allowed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeEvents{joined: tt.joined, viewerRemoved: tt.removed}
			if tt.fail != "" {
				fake.err = eventErrorFor(tt.fail)
			}
			rec := serve(eventRouter(fake), eventRequest(tt.method, tt.target, tt.body))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				e := decodeEnvelope(t, rec)
				if e.Error.Code != tt.code {
					t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
				}
				if tt.message != "" && e.Error.Message != tt.message {
					t.Fatalf("message = %q, want %q", e.Error.Message, tt.message)
				}
			}
			if tt.contain != "" && !strings.Contains(rec.Body.String(), tt.contain) {
				t.Fatalf("body %q does not contain %q", rec.Body.String(), tt.contain)
			}
			if tt.calls != nil && !slices.Equal(fake.calls, tt.calls) {
				t.Fatalf("action calls = %q, want %q", fake.calls, tt.calls)
			}
		})
	}
}

// TestEventWritesReadTheBodyOnlyAfterTheChecks pins REQ-E076 at the route: a membership or
// creator refusal comes before the body is read, and a body is read when the checks pass.
func TestEventWritesReadTheBodyOnlyAfterTheChecks(t *testing.T) {
	t.Parallel()
	const room = "/api/v1/rooms/5/events"
	const event = room + "/7"
	tests := []struct {
		name     string
		method   string
		target   string
		body     string
		fail     string
		status   int
		bodyRead bool
	}{
		{name: "a non-member's create does not read the body", method: http.MethodPost, target: room,
			body: `{"maximumUsers":"5"}`, fail: "not_found", status: http.StatusNotFound},
		{name: "a non-creator's edit does not read the body", method: http.MethodPatch, target: event,
			body: `{"maximumUsers":"1"}`, fail: "not_creator", status: http.StatusForbidden},
		{name: "a member's create reads the body", method: http.MethodPost, target: room,
			body: `{"maximumUsers":"5"}`, status: http.StatusBadRequest, bodyRead: true},
		{name: "a creator's edit reads the body", method: http.MethodPatch, target: event,
			body: `{"maximumUsers":"1"}`, status: http.StatusBadRequest, bodyRead: true},
		{name: "a creator's edit of a body over the cap is refused after the read", method: http.MethodPatch, target: event,
			body: `{"name":"` + strings.Repeat("x", maxEventBody) + `"}`, status: http.StatusBadRequest, bodyRead: true},
		{name: "a non-creator's draw does not read the body (REQ-T055)", method: http.MethodPost, target: event + "/draws",
			body: `{"userIds":"x"}`, fail: "not_creator", status: http.StatusForbidden},
		{name: "a draw on an event with no type does not read the body (REQ-T055)", method: http.MethodPost, target: event + "/draws",
			body: `{"userIds":"x"}`, fail: "not_football_match", status: http.StatusConflict},
		{name: "a creator's draw reads the body", method: http.MethodPost, target: event + "/draws",
			body: `{"userIds":"x"}`, status: http.StatusBadRequest, bodyRead: true},
		{name: "a creator's edit that sends a type reads the body and is refused (REQ-T051)", method: http.MethodPatch, target: event,
			body: `{"type":"football_match"}`, status: http.StatusBadRequest, bodyRead: true},
		{name: "a non-creator's edit that sends a type does not read the body", method: http.MethodPatch, target: event,
			body: `{"type":"football_match"}`, fail: "not_creator", status: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeEvents{}
			if tt.fail != "" {
				fake.err = eventErrorFor(tt.fail)
			}
			rec := serve(eventRouter(fake), eventRequest(tt.method, tt.target, tt.body))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if fake.bodyRead != tt.bodyRead {
				t.Fatalf("body read = %t, want %t", fake.bodyRead, tt.bodyRead)
			}
		})
	}
}

func TestEventRoutesCheckTheSessionAndTheOriginFirst(t *testing.T) {
	t.Parallel()
	res := &fakeResolver{users: map[string]session.User{}}
	router := NewRouter(Deps{
		Pinger:     okPinger(),
		Resolver:   res,
		EventStore: unusedEventStore{},
	})
	tests := []struct {
		name   string
		method string
		target string
		token  string
		origin string
		status int
		code   string
	}{
		{name: "a read without a session is 401", method: http.MethodGet, target: "/api/v1/rooms/5/events", status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "a page without a session is 401", method: http.MethodGet, target: "/api/v1/rooms/5/events/7", status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "a create from another origin is 403 before the session", method: http.MethodPost, target: "/api/v1/rooms/5/events", origin: "https://evil.test", status: http.StatusForbidden, code: "origin_forbidden"},
		{name: "a join without a session is 401", method: http.MethodPost, target: "/api/v1/rooms/5/events/7/join", origin: testOrigin, status: http.StatusUnauthorized, code: "unauthenticated"},
		{name: "a remove from another origin is 403", method: http.MethodDelete, target: "/api/v1/rooms/5/events/7/participants/9", origin: "https://evil.test", status: http.StatusForbidden, code: "origin_forbidden"},
		{name: "a draw from another origin is 403 before the session (REQ-T055)", method: http.MethodPost, target: "/api/v1/rooms/5/events/7/draws", origin: "https://evil.test", status: http.StatusForbidden, code: "origin_forbidden"},
		{name: "a draw without an origin is 403 (REQ-T055)", method: http.MethodPost, target: "/api/v1/rooms/5/events/7/draws", status: http.StatusForbidden, code: "origin_forbidden"},
		{name: "a draw without a session is 401 (REQ-T055)", method: http.MethodPost, target: "/api/v1/rooms/5/events/7/draws", origin: testOrigin, status: http.StatusUnauthorized, code: "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(router, newRoomsRequest(tt.method, tt.target, "{}", tt.token, tt.origin))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if e := decodeEnvelope(t, rec); e.Error.Code != tt.code {
				t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
			}
		})
	}
}

// unusedEventStore is the store of the router test. A request that reaches it fails the
// test, because the session and the Origin check must refuse first.
type unusedEventStore struct{}

func (unusedEventStore) InTx(context.Context, func(events.Tx) error) error {
	return errors.New("the event store was reached before the session and the Origin check")
}
