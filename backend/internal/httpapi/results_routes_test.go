package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
	"github.com/AGranosik/halufka/backend/internal/session"
)

// fakeResults is the EV10 and PT1 action set of the route tests. Every action returns err, and
// each call is recorded. Like the service, EV10 refused for its membership, its creator or its type
// returns err before it reads the body (REQ-M072); bodyRead records whether it read its body.
// result is the answer of EV10, and points the answer of PT1.
type fakeResults struct {
	err      error
	result   *events.Result
	points   []events.MemberPoints
	calls    []string
	bodyRead bool
}

func (f *fakeResults) record(format string, args ...any) {
	f.calls = append(f.calls, fmt.Sprintf(format, args...))
}

// gatedBeforeResultBody reports whether err is a refusal that EV10 gives before it reads the body
// (REQ-M072 steps (3) to (4a)).
func gatedBeforeResultBody(err error) bool {
	return errors.Is(err, events.ErrNotFound) || errors.Is(err, events.ErrNotCreator) || errors.Is(err, events.ErrResultNotFootballMatch)
}

func (f *fakeResults) SetResultFrom(_ context.Context, userID, roomID, eventID int64, read func() (events.ResultInput, error)) (*events.Result, error) {
	if gatedBeforeResultBody(f.err) {
		return nil, f.err
	}
	f.bodyRead = true
	in, err := read()
	if err != nil {
		return nil, err
	}
	team := "null"
	if in.WinningTeam != nil {
		team = *in.WinningTeam
	}
	f.record("result user=%d room=%d event=%d draw=%d team=%s", userID, roomID, eventID, in.DrawID, team)
	if f.err != nil {
		return nil, f.err
	}
	return f.result, nil
}

func (f *fakeResults) Points(_ context.Context, userID, roomID int64) ([]events.MemberPoints, error) {
	f.record("points user=%d room=%d", userID, roomID)
	if f.err != nil {
		return nil, f.err
	}
	return f.points, nil
}

var _ resultActions = (*fakeResults)(nil)

// sampleResult is a result of the fake: declared at a time with a fraction of a second and an
// offset, as team B of draw 12.
func sampleResult() *events.Result {
	return &events.Result{ID: 40, DrawID: 12, WinningTeam: events.TeamB, DeclaredAt: time.Date(2026, 12, 7, 15, 4, 5, 987654321, time.FixedZone("CET", 3600))}
}

// sampleResultJSON is sampleResult as EV3 and EV10 return it: the time in UTC with Z, to the
// second (match results section 7.2).
const sampleResultJSON = `{"id":40,"drawId":12,"winningTeam":"B","declaredAt":"2026-12-07T14:04:05Z"}`

// resultRouter is a mux with the EV10 and PT1 routes mounted over actions.
func resultRouter(actions resultActions) http.Handler {
	mux := http.NewServeMux()
	mountResultRoutes(mux, eventGuard(), actions, slog.New(slog.DiscardHandler))
	return requestID(mux)
}

// resultErrorFor is the error that a route test expects from a refusal of EV10 or PT1.
func resultErrorFor(code string) error {
	switch code {
	case "not_found":
		return events.ErrNotFound
	case "not_creator":
		return events.ErrNotCreator
	case "not_football_match":
		return events.ErrResultNotFootballMatch
	case "validation_failed":
		return events.ErrValidation
	case "event_not_finished":
		return events.ErrEventNotFinished
	case "no_draw":
		return events.ErrNoDraw
	case "draw_not_latest":
		return events.ErrDrawNotLatest
	}
	return errors.New("route test: an unexpected internal failure")
}

// TestResultRoute covers EV10 (REQ-M071, REQ-M072) at the route: the answer, the body rules, and
// the mapping of each refusal with its text (section 7.3).
func TestResultRoute(t *testing.T) {
	t.Parallel()
	const result = "/api/v1/rooms/5/events/7/result"
	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		answer  *events.Result
		fail    string
		status  int
		code    string
		message string
		want    string
		calls   []string
	}{
		{name: "a declaration answers 200 with the result in UTC to the second (AC-M001)", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":"B"}`, answer: sampleResult(), status: http.StatusOK,
			want: `{"result":` + sampleResultJSON + `}`, calls: []string{"result user=2 room=5 event=7 draw=12 team=B"}},
		{name: "a clear answers 200 with result null (AC-M009)", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":null}`, status: http.StatusOK,
			want: `{"result":null}`, calls: []string{"result user=2 room=5 event=7 draw=12 team=null"}},
		{name: "the keys in the other order are read the same", method: http.MethodPut, target: result,
			body: `{"winningTeam":"A","drawId":3}`, answer: sampleResult(), status: http.StatusOK,
			calls: []string{"result user=2 room=5 event=7 draw=3 team=A"}},
		{name: "team C is passed to the service, which refuses it (AC-M005)", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":"C"}`, fail: "validation_failed", status: http.StatusBadRequest, code: "validation_failed",
			calls: []string{"result user=2 room=5 event=7 draw=12 team=C"}},
		{name: "a negative draw ID is an integer, passed to the service", method: http.MethodPut, target: result,
			body: `{"drawId":-1,"winningTeam":"A"}`, fail: "draw_not_latest", status: http.StatusConflict, code: "draw_not_latest",
			calls: []string{"result user=2 room=5 event=7 draw=-1 team=A"}},
		{name: "no winningTeam is validation_failed (AC-M005)", method: http.MethodPut, target: result,
			body: `{"drawId":12}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "no drawId is validation_failed (AC-M005)", method: http.MethodPut, target: result,
			body: `{"winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "drawId null is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":null,"winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "drawId \"7\" is validation_failed (AC-M005)", method: http.MethodPut, target: result,
			body: `{"drawId":"7","winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "drawId 7.0 is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":7.0,"winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "drawId 7.5 is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":7.5,"winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "winningTeam 1 is validation_failed (AC-M005)", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":1}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "winningTeam as a list is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":["A"]}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "an unknown field is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":"A","score":"2:1"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "a malformed body is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":12,`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "a second JSON value is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":"A"}{}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "an empty body is validation_failed", method: http.MethodPut, target: result,
			status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "a body over the cap is validation_failed", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":"` + strings.Repeat("A", maxEventBody) + `"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "a non-member is not_found (AC-M003)", method: http.MethodPut, target: result, body: `{"drawId":12,"winningTeam":"A"}`,
			fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "a member who is not the creator is not_creator (AC-M003)", method: http.MethodPut, target: result, body: `{"drawId":12,"winningTeam":"A"}`,
			fail: "not_creator", status: http.StatusForbidden, code: "not_creator"},
		{name: "an event with no type is not_football_match with the text of a result (AC-M002)", method: http.MethodPut, target: result,
			body: `{"drawId":12,"winningTeam":"A"}`, fail: "not_football_match", status: http.StatusConflict, code: "not_football_match",
			message: "A winner can be declared only for a football match."},
		{name: "before the time is event_not_finished (AC-M004)", method: http.MethodPut, target: result, body: `{"drawId":12,"winningTeam":"A"}`,
			fail: "event_not_finished", status: http.StatusConflict, code: "event_not_finished", message: "This match has not finished yet."},
		{name: "a match with no draw is no_draw (AC-M006)", method: http.MethodPut, target: result, body: `{"drawId":12,"winningTeam":"A"}`,
			fail: "no_draw", status: http.StatusConflict, code: "no_draw", message: "Draw teams before you declare a winner."},
		{name: "a draw that is not the latest is draw_not_latest (AC-M006)", method: http.MethodPut, target: result, body: `{"drawId":12,"winningTeam":"A"}`,
			fail: "draw_not_latest", status: http.StatusConflict, code: "draw_not_latest",
			message: "The teams have changed. Check them and declare the winner again."},
		{name: "an unexpected failure is the generic 500", method: http.MethodPut, target: result, body: `{"drawId":12,"winningTeam":"A"}`,
			fail: "internal", status: http.StatusInternalServerError, code: "internal"},
		{name: "a non-integer room is validation_failed before any action", method: http.MethodPut, target: "/api/v1/rooms/x/events/7/result",
			body: `{"drawId":12,"winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
		{name: "a non-integer event is validation_failed before any action", method: http.MethodPut, target: "/api/v1/rooms/5/events/7.0/result",
			body: `{"drawId":12,"winningTeam":"A"}`, status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeResults{result: tt.answer}
			if tt.fail != "" {
				fake.err = resultErrorFor(tt.fail)
			}
			rec := serve(resultRouter(fake), eventRequest(tt.method, tt.target, tt.body))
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
			if tt.want != "" && strings.TrimSpace(rec.Body.String()) != tt.want {
				t.Fatalf("body = %s, want %s", rec.Body.String(), tt.want)
			}
			if tt.calls != nil && !slices.Equal(fake.calls, tt.calls) {
				t.Fatalf("action calls = %q, want %q", fake.calls, tt.calls)
			}
		})
	}

	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete} {
		t.Run(method+" on the result route is 405 with Allow PUT", func(t *testing.T) {
			t.Parallel()
			fake := &fakeResults{}
			rec := serve(resultRouter(fake), eventRequest(method, result, `{"drawId":12,"winningTeam":"A"}`))
			if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodPut {
				t.Fatalf("status = %d, Allow = %q; want 405 and PUT", rec.Code, rec.Header().Get("Allow"))
			}
			if e := decodeEnvelope(t, rec); e.Error.Code != "method_not_allowed" || len(fake.calls) != 0 {
				t.Fatalf("code = %q, calls = %q; want method_not_allowed and no call", e.Error.Code, fake.calls)
			}
		})
	}
}

// TestResultRouteReadsTheBodyOnlyAfterTheChecks pins REQ-M072 at the route: a membership, creator
// or type refusal comes before the body is read, and the body is read when those checks pass.
func TestResultRouteReadsTheBodyOnlyAfterTheChecks(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		fail     string
		status   int
		bodyRead bool
	}{
		{"a non-member's result with team 1 does not read the body", "not_found", http.StatusNotFound, false},
		{"a non-creator's result with team 1 is not_creator, before the body (AC-M005)", "not_creator", http.StatusForbidden, false},
		{"a result for an event with no type with team 1 is not_football_match, before the body (AC-M005)", "not_football_match", http.StatusConflict, false},
		{"the creator's result with team 1 reads the body and is validation_failed", "", http.StatusBadRequest, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeResults{}
			if tt.fail != "" {
				fake.err = resultErrorFor(tt.fail)
			}
			rec := serve(resultRouter(fake), eventRequest(http.MethodPut, "/api/v1/rooms/5/events/7/result", `{"drawId":12,"winningTeam":1}`))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if fake.bodyRead != tt.bodyRead {
				t.Fatalf("body read = %t, want %t", fake.bodyRead, tt.bodyRead)
			}
		})
	}
}

// TestPointsRoute covers PT1 (REQ-M076) at the route: the list in the service's order, and the
// refusals.
func TestPointsRoute(t *testing.T) {
	t.Parallel()
	const points = "/api/v1/rooms/5/points"
	list := []events.MemberPoints{
		{UserID: 9, Login: "bob_01", Name: "Bob", Surname: "Lee", Points: 3, Appearances: 5},
		{UserID: 2, Login: loginUser, Name: "Anna", Surname: "Kovacs", Points: 0, Appearances: 0},
	}
	tests := []struct {
		name   string
		target string
		origin string
		list   []events.MemberPoints
		fail   string
		status int
		code   string
		want   string
		calls  []string
	}{
		{name: "the list answers 200 in the order of the service, with login, name, surname, points and appearances, 0 included, and no win ratio (AC-M014, REQ-PS050, AC-PS007)", target: points,
			list: list, status: http.StatusOK,
			want: `{"points":[{"userId":9,"login":"bob_01","name":"Bob","surname":"Lee","points":3,"appearances":5},` +
				`{"userId":2,"login":"alice_01","name":"Anna","surname":"Kovacs","points":0,"appearances":0}]}`,
			calls: []string{"points user=2 room=5"}},
		{name: "an empty list is an empty array", target: points, status: http.StatusOK, want: `{"points":[]}`},
		{name: "a read from another origin is served: PT1 has no Origin check (REQ-E044)", target: points, origin: "https://evil.test",
			list: list, status: http.StatusOK, calls: []string{"points user=2 room=5"}},
		{name: "a non-member is not_found (AC-M014)", target: points, fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "an unexpected failure is the generic 500", target: points, fail: "internal", status: http.StatusInternalServerError, code: "internal"},
		{name: "a non-integer room is validation_failed before any action", target: "/api/v1/rooms/five/points",
			status: http.StatusBadRequest, code: "validation_failed", calls: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeResults{points: tt.list}
			if tt.fail != "" {
				fake.err = resultErrorFor(tt.fail)
			}
			rec := serve(resultRouter(fake), newRoomsRequest(http.MethodGet, tt.target, "", eventToken, tt.origin))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				if e := decodeEnvelope(t, rec); e.Error.Code != tt.code {
					t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
				}
			}
			if tt.want != "" && strings.TrimSpace(rec.Body.String()) != tt.want {
				t.Fatalf("body = %s, want %s", rec.Body.String(), tt.want)
			}
			if tt.calls != nil && !slices.Equal(fake.calls, tt.calls) {
				t.Fatalf("action calls = %q, want %q", fake.calls, tt.calls)
			}
		})
	}

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run(method+" on the points route is 405 with Allow GET", func(t *testing.T) {
			t.Parallel()
			fake := &fakeResults{}
			rec := serve(resultRouter(fake), eventRequest(method, points, `{}`))
			if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != http.MethodGet || len(fake.calls) != 0 {
				t.Fatalf("status = %d, Allow = %q, calls %q; want 405, GET and no call", rec.Code, rec.Header().Get("Allow"), fake.calls)
			}
		})
	}
}

// TestResultDeclaredOnTheDrawAndTheEdit covers REQ-M073 at the routes EV9 and EV4: each refusal is
// 409 result_declared with the text of its dialog (section 7.3).
func TestResultDeclaredOnTheDrawAndTheEdit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		err     error
		message string
	}{
		{"a draw while a result exists (AC-M007)", http.MethodPost, "/api/v1/rooms/5/events/7/draws", `{"userIds":[2,9]}`,
			events.ErrResultBlocksDraw, "A winner has been declared. Clear the result to draw again."},
		{"a new time while a result exists (AC-M008)", http.MethodPatch, "/api/v1/rooms/5/events/7", `{"startsAt":"2026-12-09T10:00:00Z"}`,
			events.ErrResultBlocksTimeChange, "A winner has been declared. Clear the result to change the time."},
	}
	for _, tt := range tests {
		t.Run(tt.name+" is 409 result_declared", func(t *testing.T) {
			t.Parallel()
			fake := &fakeEvents{football: true, err: tt.err}
			rec := serve(eventRouter(fake), eventRequest(tt.method, tt.target, tt.body))
			if rec.Code != http.StatusConflict {
				t.Fatalf("status = %d, want 409; body %q", rec.Code, rec.Body.String())
			}
			if e := decodeEnvelope(t, rec); e.Error.Code != "result_declared" || e.Error.Message != tt.message {
				t.Fatalf("error = %+v, want result_declared with %q", e.Error, tt.message)
			}
		})
	}
}

// TestResultRoutesCheckTheSessionAndTheOriginFirst covers REQ-M072 steps (1) and (2) and REQ-M076
// at the router: EV10 runs the Origin check and then the session check; PT1 the session check only.
func TestResultRoutesCheckTheSessionAndTheOriginFirst(t *testing.T) {
	t.Parallel()
	router := NewRouter(Deps{
		Pinger:     okPinger(),
		Resolver:   &fakeResolver{users: map[string]session.User{}},
		EventStore: unusedEventStore{},
	})
	tests := []struct {
		name   string
		method string
		target string
		origin string
		status int
		code   string
	}{
		{"a result from another origin is 403 before the session", http.MethodPut, "/api/v1/rooms/5/events/7/result", "https://evil.test", http.StatusForbidden, "origin_forbidden"},
		{"a result without an origin is 403", http.MethodPut, "/api/v1/rooms/5/events/7/result", "", http.StatusForbidden, "origin_forbidden"},
		{"a result without a session is 401", http.MethodPut, "/api/v1/rooms/5/events/7/result", testOrigin, http.StatusUnauthorized, "unauthenticated"},
		{"a result with a bad path and no session is 401, before the path (REQ-M072)", http.MethodPut, "/api/v1/rooms/x/events/7/result", testOrigin,
			http.StatusUnauthorized, "unauthenticated"},
		{"the points without a session are 401", http.MethodGet, "/api/v1/rooms/5/points", "", http.StatusUnauthorized, "unauthenticated"},
		{"the points from another origin without a session are 401: no Origin check (REQ-M076)", http.MethodGet, "/api/v1/rooms/5/points", "https://evil.test",
			http.StatusUnauthorized, "unauthenticated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := serve(router, newRoomsRequest(tt.method, tt.target, `{"drawId":1,"winningTeam":"A"}`, "", tt.origin))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if e := decodeEnvelope(t, rec); e.Error.Code != tt.code {
				t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
			}
		})
	}
}
