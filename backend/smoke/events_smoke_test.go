//go:build smoke

package smoke

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"testing"
	"time"
)

// The event cases (REQ-E061) run after the rooms cases, in the same run, with the room and
// the accounts of the rooms cases, over the HTTPS listener. Each request has the 10-second
// limit of REQ-R045, because the browsers of the rooms cases carry it.
//
// The rooms cases leave the joiner outside the room and revoke the link. So the event steps
// first make a new link (step 0), and each of the two members joins through it (step 0a).
// The event has a maximum of 2 (OQ-E67). The joiner takes the second seat, and the outsider
// is refused with event_full (steps 2 and 3).
const (
	// eventSmokeMaximum is the maximum of the smoke event (OQ-E67).
	eventSmokeMaximum = 2
	// eventSmokeLead is how long after the test's clock time the smoke event starts
	// (OQ-E68 and the smoke-test start time of section 12).
	eventSmokeLead = 24 * time.Hour
	// eventFullText is the approved text of REQ-E018.
	eventFullText = "This event is full."
)

func roomEventsPath(roomID int64) string { return roomPath(roomID) + "/events" }

func eventPath(roomID, eventID int64) string {
	return roomEventsPath(roomID) + "/" + strconv.FormatInt(eventID, 10)
}

// eventBody is an event as EV1 returns it. Type and TeamSize are nil for an event with no type
// (docs/spec/event-types.md section 7.2).
type eventBody struct {
	ID               int64   `json:"id"`
	RoomID           int64   `json:"roomId"`
	Name             string  `json:"name"`
	StartsAt         string  `json:"startsAt"`
	MaximumUsers     int     `json:"maximumUsers"`
	ParticipantCount int     `json:"participantCount"`
	Type             *string `json:"type"`
	TeamSize         *int    `json:"teamSize"`
}

// eventJoinBody is the answer of EV6.
type eventJoinBody struct {
	EventID int64  `json:"eventId"`
	Name    string `json:"name"`
	Joined  bool   `json:"joined"`
}

// eventCall sends one request of the event routes as eventSend does, checks the status and
// returns the response.
func eventCall(t *testing.T, b *browser, method, path string, body any, want int) response {
	t.Helper()
	r := eventSend(t, b, method, path, body)
	if r.status != want {
		t.Fatalf("%s %s: status = %d, want %d; body: %s", method, b.stack.origin+path, r.status, want, r.body)
	}
	return r
}

// eventSend sends one request of the event routes as a browser does: with the Origin of the
// stack on the requests that change data, and no Origin on GET. A JSON body is sent when body
// is not nil. It returns the response with any status.
func eventSend(t *testing.T, b *browser, method, path string, body any) response {
	t.Helper()
	target := b.stack.origin + path
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encoding the body of %s %s: %v", method, target, err)
		}
		payload = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, target, payload)
	if err != nil {
		t.Fatalf("building %s %s: %v", method, target, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet {
		req.Header.Set("Origin", b.stack.origin)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body of %s %s: %v", method, target, err)
	}
	return response{status: resp.StatusCode, header: resp.Header, body: got}
}

// joinRoomByLink checks the link and joins the room through it, as the rooms cases do
// (routes R10 and R11). The user is not a member when it starts, so the check says so.
func (f *roomsFlow) joinRoomByLink(t *testing.T, b *browser) {
	t.Helper()
	check := decodeBody[checkBody](t, b.call(t, http.MethodPost, pathInvitationCheck, tokenRequest(f.token), http.StatusOK))
	if check.RoomID != f.beta.ID || check.IsMember {
		t.Fatalf("check through the new link = %+v, want room %d and isMember false", check, f.beta.ID)
	}
	join := decodeBody[joinBody](t, b.call(t, http.MethodPost, pathInvitationJoin, tokenRequest(f.token), http.StatusOK))
	if join.RoomID != f.beta.ID || !join.Joined {
		t.Fatalf("join through the new link = %+v, want room %d and joined true", join, f.beta.ID)
	}
}

// eventSteps returns the event cases of REQ-E061, in order, then the event type cases of
// AC-T019, and then the match result cases of AC-M020 (docs/spec/match-results.md). They run
// after the rooms steps, and they need the state those steps leave.
func (f *roomsFlow) eventSteps() []struct {
	name string
	run  func(*testing.T)
} {
	d := &drawFlow{roomsFlow: f}
	steps := append([]struct {
		name string
		run  func(*testing.T)
	}{
		{"REQ-E061 step 0: the creator creates a new invitation link", f.eventLink},
		{"REQ-E061 step 0a: the joiner and the outsider join the room through the new link", f.eventMembers},
		{"REQ-E061 step 1: the creator creates an event with a maximum of 2", f.createEvent},
		{"REQ-E061 step 2: the joiner joins the event", f.joinEvent},
		{"REQ-E061 step 3: the outsider is refused with event_full", f.outsiderRefused},
	}, d.drawSteps()...)
	return append(steps, (&resultFlow{drawFlow: d}).resultSteps()...)
}

// eventLink is step 0: the creator makes a new link, since the rooms cases revoked the last.
func (f *roomsFlow) eventLink(t *testing.T) {
	r := f.creatorB.call(t, http.MethodPut, invitationPath(f.beta.ID), nil, http.StatusCreated)
	f.token = tokenOf(t, decodeBody[createdLinkBody](t, r).URL)
}

// eventMembers is step 0a: each of the two members joins the room through the new link.
func (f *roomsFlow) eventMembers(t *testing.T) {
	f.joinRoomByLink(t, f.joinerB)
	f.joinRoomByLink(t, f.outsiderB)
	requireRoom(t, findRoom(t, listRooms(t, f.outsiderB), f.beta.ID), f.betaName, roleMember, 3)
}

// createEvent is step 1: the creator creates the event with a maximum of 2, and a start one
// day after the test's clock time, cut to the minute and sent in UTC with Z (REQ-E010).
func (f *roomsFlow) createEvent(t *testing.T) {
	f.eventStarts = time.Now().UTC().Add(eventSmokeLead).Truncate(time.Minute).Format(time.RFC3339)
	body := map[string]any{
		"name":         "Party " + f.tag,
		"startsAt":     f.eventStarts,
		"maximumUsers": eventSmokeMaximum,
	}
	ev := decodeBody[eventBody](t, eventCall(t, f.creatorB, http.MethodPost, roomEventsPath(f.beta.ID), body, http.StatusCreated))
	if ev.ID < 1 || ev.RoomID != f.beta.ID || ev.MaximumUsers != eventSmokeMaximum || ev.ParticipantCount != 1 {
		t.Fatalf("event = %+v, want a maximum of %d with one seat used", ev, eventSmokeMaximum)
	}
	if ev.StartsAt != f.eventStarts {
		t.Fatalf("startsAt = %q, want %q (UTC, ending in Z)", ev.StartsAt, f.eventStarts)
	}
	f.event = ev
}

// joinEvent is step 2: the joiner takes the second seat.
func (f *roomsFlow) joinEvent(t *testing.T) {
	join := decodeBody[eventJoinBody](t,
		eventCall(t, f.joinerB, http.MethodPost, eventPath(f.beta.ID, f.event.ID)+"/join", nil, http.StatusOK))
	if join.EventID != f.event.ID || !join.Joined {
		t.Fatalf("join = %+v, want event %d and joined true", join, f.event.ID)
	}
}

// outsiderRefused is step 3: the outsider is an active member, and the event is full.
func (f *roomsFlow) outsiderRefused(t *testing.T) {
	r := eventCall(t, f.outsiderB, http.MethodPost, eventPath(f.beta.ID, f.event.ID)+"/join", nil, http.StatusConflict)
	requireError(t, r, "event_full", eventFullText)
}

// The event type cases (docs/spec/event-types.md AC-T019) run after REQ-E061 step 3, with the
// same room and the accounts creator, joiner and outsider. The football match has a maximum of 3
// and a team size of 2, so the joiner and the outsider both fit, and a draw takes exactly 2.
const (
	matchSmokeMaximum  = 3
	matchSmokeTeamSize = 2
	footballMatch      = "football_match"
)

// drawnAtPattern is a draw time: RFC 3339 in UTC with Z, to the second (event-types section 7.2).
var drawnAtPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)

// drawFlow is the state of the event type cases: the football match, the user IDs of the three
// accounts, and the draw of step (10).
type drawFlow struct {
	*roomsFlow
	match                           eventBody
	creatorID, joinerID, outsiderID int64
	first                           drawBody
}

// teamMemberBody, teamBody and drawBody are a draw as EV9 returns it and as EV3 latestDraw
// carries it.
type teamMemberBody struct {
	UserID  int64  `json:"userId"`
	Login   string `json:"login"`
	Name    string `json:"name"`
	Surname string `json:"surname"`
	InEvent bool   `json:"inEvent"`
}

type teamBody struct {
	Team    string           `json:"team"`
	Members []teamMemberBody `json:"members"`
}

type drawBody struct {
	ID      int64      `json:"id"`
	DrawnAt string     `json:"drawnAt"`
	Teams   []teamBody `json:"teams"`
}

// eventPageBody is the part of EV3 that the draw cases read.
type eventPageBody struct {
	ID         int64     `json:"id"`
	LatestDraw *drawBody `json:"latestDraw"`
}

// drawSteps returns the steps of AC-T019, in order.
func (d *drawFlow) drawSteps() []struct {
	name string
	run  func(*testing.T)
} {
	return []struct {
		name string
		run  func(*testing.T)
	}{
		{"AC-T019: the user IDs of the creator, the joiner and the outsider", d.userIDs},
		{"AC-T019 step 4: the creator creates a football match with maximum 3 and team size 2", d.createMatch},
		{"AC-T019 step 4a: the same create with team size 3 is validation_failed, and no event is created", d.oddTeamSize},
		{"AC-T019 step 5: the joiner and the outsider join the football match", d.joinMatch},
		{"AC-T019 step 6: the event list carries the type and the team size of both events", d.listKinds},
		{"AC-T019 step 7: the joiner's draw is not_creator", d.joinerDraws},
		{"AC-T019 step 8: a draw of 1 user is validation_failed", d.drawOfOne},
		{"AC-T019 step 9: a draw on the event with no type is not_football_match", d.drawOnPlainEvent},
		{"AC-T019 step 10: the creator draws the creator and the joiner: one member per team", d.firstDraw},
		{"AC-T019 step 10a: a draw of the 3 users is validation_failed", d.drawOfThree},
		{"AC-T019 step 11: the outsider reads the draw of step 10 on the event page", d.outsiderReads},
		{"AC-T019 step 12: the creator draws again: a new draw is the latest", d.drawAgain},
	}
}

// userID reads the user ID of the browser's session (route GET /api/v1/auth/me).
func userID(t *testing.T, b *browser) int64 {
	t.Helper()
	return decodeBody[authBody](t, b.call(t, http.MethodGet, pathMe, nil, http.StatusOK)).User.ID
}

func (d *drawFlow) userIDs(t *testing.T) {
	d.creatorID, d.joinerID, d.outsiderID = userID(t, d.creatorB), userID(t, d.joinerB), userID(t, d.outsiderB)
}

// matchRequest is the create of the football match with teamSize, starting one day after the
// test's clock time, as REQ-E061 step 1.
func (d *drawFlow) matchRequest(teamSize int) map[string]any {
	return map[string]any{
		"name":         "Match " + d.tag,
		"startsAt":     time.Now().UTC().Add(eventSmokeLead).Truncate(time.Minute).Format(time.RFC3339),
		"maximumUsers": matchSmokeMaximum,
		"type":         footballMatch,
		"teamSize":     teamSize,
	}
}

func (d *drawFlow) drawPath() string { return eventPath(d.beta.ID, d.match.ID) + "/draws" }

// draw sends EV9 as b on path with the user IDs, and requires the status want.
func (d *drawFlow) draw(t *testing.T, b *browser, path string, want int, userIDs ...int64) response {
	t.Helper()
	return eventCall(t, b, http.MethodPost, path, map[string]any{"userIds": userIDs}, want)
}

// listEvents reads EV2 as the creator, each item as its raw keys, and requires exactly the event
// of REQ-E061 step 1 and the football match (step (4a): the refused create stored nothing).
func (d *drawFlow) listEvents(t *testing.T) map[int64]map[string]json.RawMessage {
	t.Helper()
	list := decodeBody[struct {
		Events []map[string]json.RawMessage `json:"events"`
	}](t, eventCall(t, d.creatorB, http.MethodGet, roomEventsPath(d.beta.ID), nil, http.StatusOK))
	byID := map[int64]map[string]json.RawMessage{}
	for _, item := range list.Events {
		var id int64
		if err := json.Unmarshal(item["id"], &id); err != nil {
			t.Fatalf("event list item without an ID: %v", item)
		}
		byID[id] = item
	}
	if _, ok := byID[d.event.ID]; !ok || len(byID) != 2 {
		t.Fatalf("event list = %d events, want exactly the event %d and the football match", len(byID), d.event.ID)
	}
	if _, ok := byID[d.match.ID]; !ok {
		t.Fatalf("event list has no football match %d", d.match.ID)
	}
	return byID
}

func (d *drawFlow) createMatch(t *testing.T) {
	r := eventCall(t, d.creatorB, http.MethodPost, roomEventsPath(d.beta.ID), d.matchRequest(matchSmokeTeamSize), http.StatusCreated)
	ev := decodeBody[eventBody](t, r)
	if ev.ID < 1 || ev.Type == nil || *ev.Type != footballMatch || ev.TeamSize == nil || *ev.TeamSize != matchSmokeTeamSize {
		t.Fatalf("football match = %s, want type %s and teamSize %d", r.body, footballMatch, matchSmokeTeamSize)
	}
	if ev.MaximumUsers != matchSmokeMaximum || ev.ParticipantCount != 1 {
		t.Fatalf("football match = %+v, want a maximum of %d with one seat used", ev, matchSmokeMaximum)
	}
	d.match = ev
}

func (d *drawFlow) oddTeamSize(t *testing.T) {
	r := eventCall(t, d.creatorB, http.MethodPost, roomEventsPath(d.beta.ID), d.matchRequest(3), http.StatusBadRequest)
	requireError(t, r, "validation_failed", "")
	d.listEvents(t)
}

func (d *drawFlow) joinMatch(t *testing.T) {
	for _, b := range []*browser{d.joinerB, d.outsiderB} {
		join := decodeBody[eventJoinBody](t, eventCall(t, b, http.MethodPost, eventPath(d.beta.ID, d.match.ID)+"/join", nil, http.StatusOK))
		if join.EventID != d.match.ID || !join.Joined {
			t.Fatalf("join = %+v, want event %d and joined true", join, d.match.ID)
		}
	}
}

func (d *drawFlow) listKinds(t *testing.T) {
	byID := d.listEvents(t)
	want := map[int64][2]string{
		d.match.ID: {`"` + footballMatch + `"`, strconv.Itoa(matchSmokeTeamSize)},
		d.event.ID: {"null", "null"},
	}
	for id, kind := range want {
		item := byID[id]
		eventType, okType := item["type"]
		teamSize, okSize := item["teamSize"]
		if !okType || !okSize || string(eventType) != kind[0] || string(teamSize) != kind[1] {
			t.Fatalf("event %d has type %s and teamSize %s, want %s and %s", id, eventType, teamSize, kind[0], kind[1])
		}
	}
}

func (d *drawFlow) joinerDraws(t *testing.T) {
	requireError(t, d.draw(t, d.joinerB, d.drawPath(), http.StatusForbidden, d.creatorID, d.joinerID), "not_creator", "")
}

func (d *drawFlow) drawOfOne(t *testing.T) {
	requireError(t, d.draw(t, d.creatorB, d.drawPath(), http.StatusBadRequest, d.creatorID), "validation_failed", "")
}

func (d *drawFlow) drawOnPlainEvent(t *testing.T) {
	path := eventPath(d.beta.ID, d.event.ID) + "/draws"
	requireError(t, d.draw(t, d.creatorB, path, http.StatusConflict, d.creatorID), "not_football_match", "")
}

// requireDrawOf checks that dr has team A then team B with one member each, and that the two
// users are each in exactly one team, with a draw time to the second in UTC.
func requireDrawOf(t *testing.T, dr drawBody, users ...int64) {
	t.Helper()
	if dr.ID < 1 || !drawnAtPattern.MatchString(dr.DrawnAt) {
		t.Fatalf("draw = %+v, want an ID and a drawnAt in UTC to the second", dr)
	}
	if len(dr.Teams) != 2 || dr.Teams[0].Team != "A" || dr.Teams[1].Team != "B" {
		t.Fatalf("teams = %+v, want team A then team B", dr.Teams)
	}
	var got []int64
	for _, team := range dr.Teams {
		if len(team.Members) != 1 {
			t.Fatalf("team %s = %+v, want one member", team.Team, team.Members)
		}
		m := team.Members[0]
		if m.Login == "" || m.Name == "" || m.Surname == "" || !m.InEvent {
			t.Fatalf("member %+v, want login, name, surname and inEvent true", m)
		}
		got = append(got, m.UserID)
	}
	slices.Sort(got)
	want := slices.Clone(users)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("drawn users = %v, want each of %v in exactly one team", got, want)
	}
}

func (d *drawFlow) firstDraw(t *testing.T) {
	d.first = decodeBody[drawBody](t, d.draw(t, d.creatorB, d.drawPath(), http.StatusCreated, d.creatorID, d.joinerID))
	requireDrawOf(t, d.first, d.creatorID, d.joinerID)
}

func (d *drawFlow) drawOfThree(t *testing.T) {
	r := d.draw(t, d.creatorB, d.drawPath(), http.StatusBadRequest, d.creatorID, d.joinerID, d.outsiderID)
	requireError(t, r, "validation_failed", "")
}

// latestDraw reads EV3 of the football match as b and returns its latest draw.
func (d *drawFlow) latestDraw(t *testing.T, b *browser) drawBody {
	t.Helper()
	page := decodeBody[eventPageBody](t, eventCall(t, b, http.MethodGet, eventPath(d.beta.ID, d.match.ID), nil, http.StatusOK))
	if page.ID != d.match.ID || page.LatestDraw == nil {
		t.Fatalf("event page = %+v, want the football match with a latest draw", page)
	}
	return *page.LatestDraw
}

func (d *drawFlow) outsiderReads(t *testing.T) {
	if got := d.latestDraw(t, d.outsiderB); !reflect.DeepEqual(got, d.first) {
		t.Fatalf("latestDraw = %+v, want the draw of step 10 %+v", got, d.first)
	}
}

func (d *drawFlow) drawAgain(t *testing.T) {
	again := decodeBody[drawBody](t, d.draw(t, d.creatorB, d.drawPath(), http.StatusCreated, d.creatorID, d.joinerID))
	requireDrawOf(t, again, d.creatorID, d.joinerID)
	if again.ID <= d.first.ID {
		t.Fatalf("new draw ID %d, want above the draw of step 10 (%d)", again.ID, d.first.ID)
	}
	if got := d.latestDraw(t, d.creatorB); got.ID != again.ID {
		t.Fatalf("latestDraw ID = %d, want the new draw %d", got.ID, again.ID)
	}
}

// The match result cases (docs/spec/match-results.md AC-M020) run after AC-T019 step (12), with
// the same room and the accounts creator, joiner and outsider, who are then its only active
// members. A match cannot be created in the past, and the smoke test cannot set the clock of the
// stack. So step (13) creates a match that starts 2 minutes after the test's clock time, cut to
// the minute, and step (18) sends the declaration again every 5 seconds until the start time has
// passed, for up to 4 minutes after it (REQ-M012: a match counts as finished from its start minute).
const (
	resultSmokeLead  = 2 * time.Minute
	resultRetryEvery = 5 * time.Second
	resultRetryFor   = 4 * time.Minute
	resultSmokeMax   = 2
	resultSmokeTeam  = 2
)

// resultBody is a result as EV3 and EV10 carry it (match results section 7.2).
type resultBody struct {
	ID          int64  `json:"id"`
	DrawID      int64  `json:"drawId"`
	WinningTeam string `json:"winningTeam"`
	DeclaredAt  string `json:"declaredAt"`
}

// pointsRowBody is one row of the PT1 list. Appearances is a pointer so that a row without the
// field is told apart from a row with 0 (AC-PS010).
type pointsRowBody struct {
	UserID      int64  `json:"userId"`
	Login       string `json:"login"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	Points      int    `json:"points"`
	Appearances *int   `json:"appearances"`
}

// pointsAndAppearances is the points and the appearances that requireRoomPoints wants for a user.
type pointsAndAppearances struct {
	points, appearances int
}

// resultFlow is the state of the match result cases: the football match M of step (13) and its
// start time S, the draw D of step (15), the team W that holds the joiner and the team L that
// holds the creator, and the result R1 of step (18).
type resultFlow struct {
	*drawFlow
	matchM        eventBody
	starts        time.Time
	drawID        int64
	winner, loser string
	first         resultBody
}

// resultSteps returns the steps (13) to (22) of AC-M020, in order.
func (r *resultFlow) resultSteps() []struct {
	name string
	run  func(*testing.T)
} {
	return []struct {
		name string
		run  func(*testing.T)
	}{
		{"AC-M020 step 13: the creator creates a football match that starts 2 minutes after the test clock", r.createMatchM},
		{"AC-M020 step 14: the joiner joins the match", r.joinMatchM},
		{"AC-M020 step 15: the creator draws the creator and the joiner", r.drawMatchM},
		{"AC-M020 step 16: a declaration before the start time is event_not_finished", r.declareTooEarly},
		{"AC-M020 step 17: the joiner's declaration is not_creator", r.joinerDeclares},
		{"AC-M020 step 17a: a declaration on the event with no type is not_football_match", r.declareOnPlainEvent},
		{"AC-M020 step 18: the creator declares the joiner's team once the start time has passed", r.declareWinner},
		{"AC-M020 step 19: the outsider reads the result, the points and the appearances (AC-PS010)", r.outsiderReadsResult},
		{"AC-M020 step 20: a draw while the result exists is result_declared", r.drawBlocked},
		{"AC-M020 step 21: the creator changes the result to the creator's team", r.changeResult},
		{"AC-M020 step 22: the creator clears the result", r.clearResult},
	}
}

func (r *resultFlow) resultPath(eventID int64) string {
	return eventPath(r.beta.ID, eventID) + "/result"
}

func (r *resultFlow) pointsPath() string { return roomPath(r.beta.ID) + "/points" }

// resultRequest is the body of EV10 for D with team; an empty team is null, a clear.
func (r *resultFlow) resultRequest(team string) map[string]any {
	body := map[string]any{"drawId": r.drawID, "winningTeam": nil}
	if team != "" {
		body["winningTeam"] = team
	}
	return body
}

// resultOf reads the result key of an EV3 or EV10 answer. The key must be present; it returns nil
// for null.
func resultOf(t *testing.T, resp response) *resultBody {
	t.Helper()
	raw, ok := decodeBody[map[string]json.RawMessage](t, resp)["result"]
	if !ok {
		t.Fatalf("answer has no result key; body: %s", resp.body)
	}
	var res *resultBody
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("result is not the result object or null: %v; body: %s", err, resp.body)
	}
	return res
}

// errorCodeOf returns the error code of an error envelope, or "" when the body is not one.
func errorCodeOf(resp response) string {
	var e struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(resp.body, &e); err != nil {
		return ""
	}
	return e.Error.Code
}

// pageResult reads EV3 of M as b and returns its result.
func (r *resultFlow) pageResult(t *testing.T, b *browser) *resultBody {
	t.Helper()
	return resultOf(t, eventCall(t, b, http.MethodGet, eventPath(r.beta.ID, r.matchM.ID), nil, http.StatusOK))
}

// requireRoomPoints reads PT1 as b and requires exactly the creator, the joiner and the outsider,
// each with login, name and surname, and with the points and the appearances of want; every row
// carries the field appearances (AC-PS010). When first is not 0, that user must be the first row.
func (r *resultFlow) requireRoomPoints(t *testing.T, b *browser, first int64, want map[int64]pointsAndAppearances) {
	t.Helper()
	list := decodeBody[struct {
		Points []pointsRowBody `json:"points"`
	}](t, eventCall(t, b, http.MethodGet, r.pointsPath(), nil, http.StatusOK))
	if len(list.Points) != len(want) {
		t.Fatalf("points = %+v, want exactly the creator, the joiner and the outsider", list.Points)
	}
	for _, row := range list.Points {
		if row.Appearances == nil {
			t.Fatalf("points row %+v has no field appearances (AC-PS010)", row)
		}
		p, ok := want[row.UserID]
		if !ok || row.Points != p.points || *row.Appearances != p.appearances || row.Login == "" || row.Name == "" || row.Surname == "" {
			t.Fatalf("points row %+v with appearances %d, want one of %+v with login, name, surname, its points and its appearances",
				row, *row.Appearances, want)
		}
	}
	if first != 0 && list.Points[0].UserID != first {
		t.Fatalf("points = %+v, want user %d first", list.Points, first)
	}
}

func (r *resultFlow) createMatchM(t *testing.T) {
	r.starts = time.Now().UTC().Truncate(time.Minute).Add(resultSmokeLead)
	body := map[string]any{
		"name":         "Result " + r.tag,
		"startsAt":     r.starts.Format(time.RFC3339),
		"maximumUsers": resultSmokeMax,
		"type":         footballMatch,
		"teamSize":     resultSmokeTeam,
	}
	resp := eventCall(t, r.creatorB, http.MethodPost, roomEventsPath(r.beta.ID), body, http.StatusCreated)
	ev := decodeBody[eventBody](t, resp)
	if ev.ID < 1 || ev.Type == nil || *ev.Type != footballMatch || ev.TeamSize == nil || *ev.TeamSize != resultSmokeTeam {
		t.Fatalf("football match = %s, want type %s and teamSize %d", resp.body, footballMatch, resultSmokeTeam)
	}
	r.matchM = ev
}

func (r *resultFlow) joinMatchM(t *testing.T) {
	join := decodeBody[eventJoinBody](t, eventCall(t, r.joinerB, http.MethodPost, eventPath(r.beta.ID, r.matchM.ID)+"/join", nil, http.StatusOK))
	if join.EventID != r.matchM.ID || !join.Joined {
		t.Fatalf("join = %+v, want event %d and joined true", join, r.matchM.ID)
	}
}

func (r *resultFlow) drawMatchM(t *testing.T) {
	path := eventPath(r.beta.ID, r.matchM.ID) + "/draws"
	dr := decodeBody[drawBody](t, r.draw(t, r.creatorB, path, http.StatusCreated, r.creatorID, r.joinerID))
	requireDrawOf(t, dr, r.creatorID, r.joinerID)
	r.drawID = dr.ID
	for _, team := range dr.Teams {
		if team.Members[0].UserID == r.joinerID {
			r.winner = team.Team
		} else {
			r.loser = team.Team
		}
	}
}

func (r *resultFlow) declareTooEarly(t *testing.T) {
	resp := eventCall(t, r.creatorB, http.MethodPut, r.resultPath(r.matchM.ID), r.resultRequest(r.winner), http.StatusConflict)
	requireError(t, resp, "event_not_finished", "")
}

func (r *resultFlow) joinerDeclares(t *testing.T) {
	resp := eventCall(t, r.joinerB, http.MethodPut, r.resultPath(r.matchM.ID), r.resultRequest(r.winner), http.StatusForbidden)
	requireError(t, resp, "not_creator", "")
}

func (r *resultFlow) declareOnPlainEvent(t *testing.T) {
	resp := eventCall(t, r.creatorB, http.MethodPut, r.resultPath(r.event.ID), r.resultRequest(r.winner), http.StatusConflict)
	requireError(t, resp, "not_football_match", "")
}

// declareWinner is step (18): it sends the declaration of step (16) again every 5 seconds while
// the answer is event_not_finished and the test clock is less than 4 minutes after S.
func (r *resultFlow) declareWinner(t *testing.T) {
	deadline := r.starts.Add(resultRetryFor)
	for {
		resp := eventSend(t, r.creatorB, http.MethodPut, r.resultPath(r.matchM.ID), r.resultRequest(r.winner))
		if resp.status == http.StatusOK {
			res := resultOf(t, resp)
			if res == nil || res.ID < 1 || res.DrawID != r.drawID || res.WinningTeam != r.winner || !drawnAtPattern.MatchString(res.DeclaredAt) {
				t.Fatalf("result = %s, want draw %d, team %s and declaredAt in UTC to the second", resp.body, r.drawID, r.winner)
			}
			r.first = *res
			return
		}
		if resp.status != http.StatusConflict || errorCodeOf(resp) != "event_not_finished" {
			t.Fatalf("declaration: status = %d, body: %s; want 200, or 409 event_not_finished before the start time", resp.status, resp.body)
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("declaration still event_not_finished at %s, 4 minutes after the start time %s", time.Now().UTC().Format(time.RFC3339), r.starts.Format(time.RFC3339))
		}
		select {
		case <-t.Context().Done():
			t.Fatal("the test ended while the declaration waited for the start time")
		case <-time.After(resultRetryEvery):
		}
	}
}

func (r *resultFlow) outsiderReadsResult(t *testing.T) {
	got := r.pageResult(t, r.outsiderB)
	if got == nil || got.ID != r.first.ID || got.DrawID != r.drawID || got.WinningTeam != r.winner {
		t.Fatalf("result on the event page = %+v, want result %d of draw %d with team %s", got, r.first.ID, r.drawID, r.winner)
	}
	r.requireRoomPoints(t, r.outsiderB, r.joinerID, map[int64]pointsAndAppearances{
		r.joinerID: {1, 1}, r.creatorID: {0, 1}, r.outsiderID: {0, 0},
	})
}

func (r *resultFlow) drawBlocked(t *testing.T) {
	path := eventPath(r.beta.ID, r.matchM.ID) + "/draws"
	requireError(t, r.draw(t, r.creatorB, path, http.StatusConflict, r.creatorID, r.joinerID), "result_declared", "")
}

func (r *resultFlow) changeResult(t *testing.T) {
	resp := eventCall(t, r.creatorB, http.MethodPut, r.resultPath(r.matchM.ID), r.resultRequest(r.loser), http.StatusOK)
	got := resultOf(t, resp)
	if got == nil || got.WinningTeam != r.loser || got.ID <= r.first.ID {
		t.Fatalf("changed result = %s, want team %s with an ID above %d", resp.body, r.loser, r.first.ID)
	}
	r.requireRoomPoints(t, r.creatorB, r.creatorID, map[int64]pointsAndAppearances{
		r.creatorID: {1, 1}, r.joinerID: {0, 1}, r.outsiderID: {0, 0},
	})
}

func (r *resultFlow) clearResult(t *testing.T) {
	resp := eventCall(t, r.creatorB, http.MethodPut, r.resultPath(r.matchM.ID), r.resultRequest(""), http.StatusOK)
	if got := resultOf(t, resp); got != nil {
		t.Fatalf("cleared result = %s, want result null", resp.body)
	}
	if got := r.pageResult(t, r.creatorB); got != nil {
		t.Fatalf("result on the event page = %+v, want null after the clear", got)
	}
	r.requireRoomPoints(t, r.creatorB, 0, map[int64]pointsAndAppearances{
		r.creatorID: {0, 0}, r.joinerID: {0, 0}, r.outsiderID: {0, 0},
	})
}
