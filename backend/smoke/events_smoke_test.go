//go:build smoke

package smoke

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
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

// eventBody is an event as EV1 returns it.
type eventBody struct {
	ID               int64  `json:"id"`
	RoomID           int64  `json:"roomId"`
	Name             string `json:"name"`
	StartsAt         string `json:"startsAt"`
	MaximumUsers     int    `json:"maximumUsers"`
	ParticipantCount int    `json:"participantCount"`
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

// eventSteps returns the event cases of REQ-E061, in order. They run after the rooms steps,
// and they need the state those steps leave.
func (f *roomsFlow) eventSteps() []struct {
	name string
	run  func(*testing.T)
} {
	return []struct {
		name string
		run  func(*testing.T)
	}{
		{"REQ-E061 step 0: the creator creates a new invitation link", f.eventLink},
		{"REQ-E061 step 0a: the joiner and the outsider join the room through the new link", f.eventMembers},
		{"REQ-E061 step 1: the creator creates an event with a maximum of 2", f.createEvent},
		{"REQ-E061 step 2: the joiner joins the event", f.joinEvent},
		{"REQ-E061 step 3: the outsider is refused with event_full", f.outsiderRefused},
	}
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
