package httpapi

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// sampleDrawJSON is sampleDraw as EV3 and EV9 return it: the time in UTC with Z, to the second,
// and team B with an empty member list (event-types section 7.2).
const sampleDrawJSON = `{"id":12,"drawnAt":"2026-12-07T14:04:05Z","teams":[` +
	`{"team":"A","members":[{"userId":2,"login":"alice_01","name":"Anna","surname":"Kovacs","inEvent":true},` +
	`{"userId":9,"login":"bob_01","name":"Bob","surname":"Lee","inEvent":false}]},` +
	`{"team":"B","members":[]}]}`

// TestEventRoutesCarryTheTypeAndTheTeamSize covers the type and team size fields of EV1 to EV4,
// and latestDraw and result of EV3 (REQ-T050 to REQ-T052, REQ-T058, REQ-M070).
func TestEventRoutesCarryTheTypeAndTheTeamSize(t *testing.T) {
	t.Parallel()
	const room = "/api/v1/rooms/5/events"
	const event = room + "/7"
	const fields = `"name":"Match","startsAt":"2026-12-07T14:30:00+01:00","maximumUsers":4`
	tests := []struct {
		name     string
		method   string
		target   string
		body     string
		football bool
		draw     bool
		result   bool
		fail     string
		status   int
		code     string
		contain  []string
		check    func(t *testing.T, f *fakeEvents)
	}{
		{name: "create of a football match passes the type and the team size, and answers both (AC-T001)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":"football_match","teamSize":4}`, football: true, status: http.StatusCreated,
			contain: []string{`"participantCount":1,"type":"football_match","teamSize":4}`},
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if in := f.createIn; in.Type == nil || *in.Type != "football_match" || in.TeamSize == nil || *in.TeamSize != 4 {
					t.Fatalf("create input = %+v, want type football_match and team size 4", in)
				}
			}},
		{name: "create with no type field passes no type and no team size, and answers both null (AC-T002)", method: http.MethodPost, target: room,
			body: `{` + fields + `}`, status: http.StatusCreated, contain: []string{`"participantCount":1,"type":null,"teamSize":null}`},
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if f.createIn.Type != nil || f.createIn.TeamSize != nil {
					t.Fatalf("create input = %+v, want no type and no team size", f.createIn)
				}
			}},
		{name: "create with type null and teamSize null passes neither (AC-T002, AC-T031)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":null,"teamSize":null}`, status: http.StatusCreated,
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if f.createIn.Type != nil || f.createIn.TeamSize != nil {
					t.Fatalf("create input = %+v, want no type and no team size", f.createIn)
				}
			}},
		{name: "create with an unknown type is passed to the service, which refuses it (AC-T003)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":"basketball"}`, fail: "validation_failed", status: http.StatusBadRequest, code: "validation_failed",
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if f.createIn.Type == nil || *f.createIn.Type != "basketball" {
					t.Fatalf("create input type = %v, want basketball", f.createIn.Type)
				}
			}},
		{name: "create with type 5 is validation_failed (AC-T003)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":5}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create with teamSize 2.5 is validation_failed (AC-T029)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":"football_match","teamSize":2.5}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create with teamSize \"4\" is validation_failed (AC-T029)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":"football_match","teamSize":"4"}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create with teamSize 2.0 is validation_failed (REQ-T058)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":"football_match","teamSize":2.0}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "create with teamSize 4e0 is validation_failed (REQ-T058)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":"football_match","teamSize":4e0}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a non-member's create with type 5 is not_found (REQ-E076)", method: http.MethodPost, target: room,
			body: `{` + fields + `,"type":5}`, fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "list answers the type and the team size of a football match (AC-T001)", method: http.MethodGet, target: room, football: true,
			status:  http.StatusOK,
			contain: []string{`{"events":[{"id":7,"name":"Party","startsAt":"2026-12-07T13:30:00Z","maximumUsers":4,"participantCount":1,"type":"football_match","teamSize":4}]}`}},
		{name: "the page of an event with no type answers type, teamSize, latestDraw and result null (AC-T026, REQ-M070)", method: http.MethodGet, target: event,
			status: http.StatusOK, contain: []string{`"participantCount":1,"type":null,"teamSize":null,`, `"latestDraw":null,"result":null}`}},
		{name: "the page of a football match with no draw answers latestDraw and result null (AC-T026, REQ-M070)", method: http.MethodGet, target: event, football: true,
			status: http.StatusOK, contain: []string{`"type":"football_match","teamSize":4,`, `"latestDraw":null,"result":null}`}},
		{name: "the page of a football match with no result answers the latest draw and result null (AC-T014, REQ-T052, REQ-M070)", method: http.MethodGet, target: event,
			football: true, draw: true, status: http.StatusOK, contain: []string{`"latestDraw":` + sampleDrawJSON + `,"result":null}`}},
		{name: "the page of a football match with a result answers it in UTC to the second (AC-M001, REQ-M070)", method: http.MethodGet, target: event,
			football: true, draw: true, result: true, status: http.StatusOK,
			contain: []string{`"latestDraw":` + sampleDrawJSON + `,"result":` + sampleResultJSON + `}`}},
		{name: "edit with a team size passes it as sent (AC-T033)", method: http.MethodPatch, target: event, body: `{"teamSize":2}`, football: true,
			status: http.StatusOK, contain: []string{`"type":"football_match","teamSize":4}`},
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if ts := f.editIn.TeamSize; !ts.Set || ts.Value == nil || *ts.Value != 2 {
					t.Fatalf("edit team size = %+v, want sent with 2", ts)
				}
			}},
		{name: "edit with teamSize null passes a sent null (AC-T033, REQ-T019 (1))", method: http.MethodPatch, target: event, body: `{"teamSize":null}`,
			status: http.StatusOK,
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if ts := f.editIn.TeamSize; !ts.Set || ts.Value != nil {
					t.Fatalf("edit team size = %+v, want sent with null", ts)
				}
			}},
		{name: "edit without teamSize passes it as not sent (AC-T033)", method: http.MethodPatch, target: event, body: `{"name":"Renamed"}`,
			status: http.StatusOK, contain: []string{`"type":null,"teamSize":null}`},
			check: func(t *testing.T, f *fakeEvents) {
				t.Helper()
				if ts := f.editIn.TeamSize; ts.Set || ts.Value != nil {
					t.Fatalf("edit team size = %+v, want not sent", ts)
				}
			}},
		{name: "edit with type football_match is validation_failed (AC-T004, REQ-T051)", method: http.MethodPatch, target: event,
			body: `{"type":"football_match"}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "edit with type null is validation_failed (AC-T004, REQ-T051)", method: http.MethodPatch, target: event,
			body: `{"type":null}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "edit with teamSize 2.5 is validation_failed (REQ-T058)", method: http.MethodPatch, target: event,
			body: `{"teamSize":2.5}`, status: http.StatusBadRequest, code: "validation_failed"},
		{name: "edit with teamSize \"2\" is validation_failed (REQ-T058)", method: http.MethodPatch, target: event,
			body: `{"teamSize":"2"}`, status: http.StatusBadRequest, code: "validation_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeEvents{football: tt.football}
			if tt.draw {
				fake.draw = sampleDraw()
			}
			if tt.result {
				fake.result = sampleResult()
			}
			if tt.fail != "" {
				fake.err = eventErrorFor(tt.fail)
			}
			rec := serve(eventRouter(fake), eventRequest(tt.method, tt.target, tt.body))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %q", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				if e := decodeEnvelope(t, rec); e.Error.Code != tt.code {
					t.Fatalf("code = %q, want %q", e.Error.Code, tt.code)
				}
			}
			for _, want := range tt.contain {
				if !strings.Contains(rec.Body.String(), want) {
					t.Fatalf("body %q does not contain %q", rec.Body.String(), want)
				}
			}
			if tt.check != nil {
				tt.check(t, fake)
			}
		})
	}
}

// TestEventDrawRoute covers EV9 (REQ-T053 to REQ-T055) at the route: the answer, the mapping of
// each refusal, and the body rules.
func TestEventDrawRoute(t *testing.T) {
	t.Parallel()
	const draws = "/api/v1/rooms/5/events/7/draws"
	tests := []struct {
		name    string
		method  string
		target  string
		body    string
		fail    string
		status  int
		code    string
		message string
		calls   []string
	}{
		{name: "the creator's draw answers 201 with the draw", method: http.MethodPost, target: draws, body: `{"userIds":[2,9]}`,
			status: http.StatusCreated, calls: []string{"draw user=2 room=5 event=7 users=[2 9]"}},
		{name: "a draw by a member who is not the creator is not_creator (AC-T007)", method: http.MethodPost, target: draws, body: `{"userIds":[2,9]}`,
			fail: "not_creator", status: http.StatusForbidden, code: "not_creator"},
		{name: "a draw by a non-member is not_found (AC-T007)", method: http.MethodPost, target: draws, body: `{"userIds":[2,9]}`,
			fail: "not_found", status: http.StatusNotFound, code: "not_found"},
		{name: "a draw on an event with no type is not_football_match (AC-T009, REQ-T054)", method: http.MethodPost, target: draws, body: `{"userIds":[2]}`,
			fail: "not_football_match", status: http.StatusConflict, code: "not_football_match",
			message: "Teams can be drawn only for a football match."},
		{name: "a selection refused by the service is validation_failed (AC-T008)", method: http.MethodPost, target: draws, body: `{"userIds":[2]}`,
			fail: "validation_failed", status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a selected user who is not a participant is selected_not_participant (AC-T008, REQ-T021)", method: http.MethodPost, target: draws,
			body: `{"userIds":[2,9]}`, fail: "selected_not_participant", status: http.StatusConflict, code: "selected_not_participant",
			message: "Someone you selected is no longer in the event. Check the list and draw again."},
		{name: "a body with an unknown field is validation_failed", method: http.MethodPost, target: draws, body: `{"userIds":[2,9],"team":"A"}`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a malformed body is validation_failed", method: http.MethodPost, target: draws, body: `{"userIds":`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "user IDs that are not integers are validation_failed", method: http.MethodPost, target: draws, body: `{"userIds":[2.5,9]}`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "user IDs that are not a list are validation_failed", method: http.MethodPost, target: draws, body: `{"userIds":"2,9"}`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "a non-integer event is validation_failed", method: http.MethodPost, target: "/api/v1/rooms/5/events/x/draws", body: `{"userIds":[2,9]}`,
			status: http.StatusBadRequest, code: "validation_failed"},
		{name: "an unexpected failure is the generic 500", method: http.MethodPost, target: draws, body: `{"userIds":[2,9]}`,
			fail: "internal", status: http.StatusInternalServerError, code: "internal"},
		{name: "GET on the draws route is 405", method: http.MethodGet, target: draws, status: http.StatusMethodNotAllowed, code: "method_not_allowed"},
		{name: "DELETE on the draws route is 405 (AC-T023: no route changes a draw)", method: http.MethodDelete, target: draws,
			status: http.StatusMethodNotAllowed, code: "method_not_allowed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeEvents{football: true}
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
			if tt.status == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != http.MethodPost {
				t.Fatalf("Allow = %q, want POST", rec.Header().Get("Allow"))
			}
			if tt.status == http.StatusCreated && strings.TrimSpace(rec.Body.String()) != sampleDrawJSON {
				t.Fatalf("body = %s, want %s", rec.Body.String(), sampleDrawJSON)
			}
			if tt.calls != nil && !slices.Equal(fake.calls, tt.calls) {
				t.Fatalf("action calls = %q, want %q", fake.calls, tt.calls)
			}
		})
	}

	t.Run("a draw with no member in either team answers two empty lists", func(t *testing.T) {
		t.Parallel()
		body := drawToJSON(events.Draw{ID: 3})
		if len(body.Teams) != 2 || body.Teams[0].Team != "A" || body.Teams[1].Team != "B" ||
			body.Teams[0].Members == nil || body.Teams[1].Members == nil {
			t.Fatalf("draw JSON = %+v, want teams A and B with empty member lists", body)
		}
	})
}
