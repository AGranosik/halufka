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

// eventCall sends one request of the event routes as a browser does: with the Origin of
// the stack on the requests that change data, and no Origin on GET. A JSON body is sent when
// body is not nil. It checks the status and returns the response.
func eventCall(t *testing.T, b *browser, method, path string, body any, want int) response {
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
	if resp.StatusCode != want {
		t.Fatalf("%s %s: status = %d, want %d; body: %s", method, target, resp.StatusCode, want, got)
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

// eventSteps returns the event cases of REQ-E061, in order, and then the event type cases of
// AC-T019. They run after the rooms steps, and they need the state those steps leave.
func (f *roomsFlow) eventSteps() []struct {
	name string
	run  func(*testing.T)
} {
	return append([]struct {
		name string
		run  func(*testing.T)
	}{
		{"REQ-E061 step 0: the creator creates a new invitation link", f.eventLink},
		{"REQ-E061 step 0a: the joiner and the outsider join the room through the new link", f.eventMembers},
		{"REQ-E061 step 1: the creator creates an event with a maximum of 2", f.createEvent},
		{"REQ-E061 step 2: the joiner joins the event", f.joinEvent},
		{"REQ-E061 step 3: the outsider is refused with event_full", f.outsiderRefused},
	}, f.drawSteps()...)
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
func (f *roomsFlow) drawSteps() []struct {
	name string
	run  func(*testing.T)
} {
	d := &drawFlow{roomsFlow: f}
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
