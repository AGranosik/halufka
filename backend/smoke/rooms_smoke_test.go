//go:build smoke

package smoke

import (
	"crypto/rand"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The rooms cases (AC-R027) run over the HTTPS listener, the address a browser
// uses (REQ-R045). Each request has a 10-second timeout (REQ-R045).
//
// Every run registers its own users through the registration API and creates its
// own rooms, with logins and room names that no earlier run used (REQ-R066). So
// a repeated run on the same stack does not clash. The run does not need the
// admin account, so it does not depend on the fresh database that the auth cases
// need.
//
// The invitation check (route R10) counts a failed attempt for the rate limit
// (REQ-R034): the dead-link step makes one. The count is per client address and
// lasts 15 minutes from the first failure, and it is kept in memory. After five
// runs within 15 minutes, the check answers HTTP 429. A restart of the api clears
// the count.
const (
	pathRooms           = "/api/v1/rooms"
	pathInvitationCheck = "/api/v1/invitations/check"
	pathInvitationJoin  = "/api/v1/invitations/join"
	pathHealth          = "/api/v1/health"

	roomRequestLimit = 10 * time.Second
	// invitationLifetime is the lifetime of a link (REQ-R011).
	invitationLifetime = 7 * 24 * time.Hour
	// tokenLength is the length of a token: 32 random bytes in base64url without
	// padding (REQ-R049).
	tokenLength = 43

	roleCreator = "creator"
	roleMember  = "member"
)

func roomPath(id int64) string { return pathRooms + "/" + strconv.FormatInt(id, 10) }

func invitationPath(id int64) string { return roomPath(id) + "/invitation" }

func leavePath(id int64) string { return roomPath(id) + "/leave" }

type roomBody struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	MemberCount int    `json:"memberCount"`
}

type roomListBody struct {
	Rooms []roomBody `json:"rooms"`
}

// roomPageBody is the room page of a member (route R3). A member has no invitation
// field at all, so Invitation is nil for a member.
type roomPageBody struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Members []struct {
		UserID int64 `json:"userId"`
	} `json:"members"`
	Invitation *struct {
		Active bool `json:"active"`
	} `json:"invitation"`
}

type createdLinkBody struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type checkBody struct {
	RoomID   int64  `json:"roomId"`
	RoomName string `json:"roomName"`
	IsMember bool   `json:"isMember"`
}

type joinBody struct {
	RoomID   int64  `json:"roomId"`
	RoomName string `json:"roomName"`
	Joined   bool   `json:"joined"`
}

// newRoomsBrowser returns a device with its own cookie jar and the 10-second limit
// of REQ-R045.
func (s *authStack) newRoomsBrowser(t *testing.T) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("creating cookie jar: %v", err)
	}
	return &browser{
		stack:  s,
		client: &http.Client{Transport: s.tls, Jar: jar, Timeout: roomRequestLimit},
	}
}

// randomLetters returns n random lowercase ASCII letters.
func randomLetters(t *testing.T, n int) string {
	t.Helper()
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("reading random bytes: %v", err)
	}
	for i := range buf {
		buf[i] = 'a' + buf[i]%26
	}
	return string(buf)
}

// newRunAccount returns an account that no other run can have: the login and the
// surname are random. The login is 15 letters, the surname 15 letters, and the
// password is random and not kept.
func newRunAccount(t *testing.T) account {
	t.Helper()
	return account{
		login:    "rooms" + randomLetters(t, 10),
		password: rand.Text(),
		name:     "Rooms",
		surname:  "Run" + randomLetters(t, 12),
	}
}

// tokenOf returns the token of an invitation url, which is address#token. It checks
// the form of the token (REQ-R049).
func tokenOf(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil || u.Host == "" || u.Path != "" {
		t.Fatalf("invitation url = %q, want an address with a host and no path, then #token", link)
	}
	token := u.Fragment
	if len(token) != tokenLength {
		t.Fatalf("token in %q has %d characters, want %d", link, len(token), tokenLength)
	}
	for _, c := range token {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_' {
			t.Fatalf("token in %q has the character %q, want base64url", link, c)
		}
	}
	return token
}

// listRooms returns the rooms list of b (route R2).
func listRooms(t *testing.T, b *browser) []roomBody {
	t.Helper()
	return decodeBody[roomListBody](t, b.call(t, http.MethodGet, pathRooms, nil, http.StatusOK)).Rooms
}

// findRoom returns the room with id from list, and fails when it is not there.
func findRoom(t *testing.T, list []roomBody, id int64) roomBody {
	t.Helper()
	for _, r := range list {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("room %d is not in the list %+v", id, list)
	return roomBody{}
}

func requireRoom(t *testing.T, got roomBody, name, role string, memberCount int) {
	t.Helper()
	if got.ID < 1 || got.Name != name || got.Role != role || got.MemberCount != memberCount {
		t.Fatalf("room = %+v, want name %q, role %q, memberCount %d", got, name, role, memberCount)
	}
}

// tokenRequest is the body of routes R10 and R11: the token is read from the URL
// fragment in the browser and sent in the body (REQ-R050).
func tokenRequest(token string) map[string]string {
	return map[string]string{"token": token}
}

// roomsFlow holds what the steps of AC-R027 share. The steps run in order, and each
// one needs the state that the steps before it left.
type roomsFlow struct {
	stack *authStack
	tag   string

	betaName  string
	alphaName string

	creator, joiner, outsider account
	creatorB, joinerB         *browser
	outsiderB                 *browser

	beta, alpha roomBody
	token       string

	// eventStarts and event are the start text and the stored event of the event cases (REQ-E061).
	eventStarts string
	event       eventBody
}

func newRoomsFlow(t *testing.T) *roomsFlow {
	t.Helper()
	tag := randomLetters(t, 10)
	return &roomsFlow{
		stack:     newAuthStack(t),
		tag:       tag,
		betaName:  "Beta " + tag,
		alphaName: "Alpha " + tag,
	}
}

// TestRoomsSmoke runs the six cases of AC-R027 in order, after a health check, and then
// the event cases of REQ-E061 with the same room and accounts. A failed step stops the
// rest, because each one needs the state of the one before.
func TestRoomsSmoke(t *testing.T) {
	f := newRoomsFlow(t)
	steps := []struct {
		name string
		run  func(*testing.T)
	}{
		{"health endpoint reports OK", f.health},
		{"AC-R001 a user creates a room", f.createRoom},
		{"AC-R002 the creator creates an invitation link", f.createLink},
		{"AC-R004 a second user joins by the link", f.joinByLink},
		{"AC-R006 a user is in two rooms, listed in order", f.twoRooms},
		{"AC-R008 a dead link is refused at the check", f.deadLink},
		{"AC-R012 a member leaves the room", f.leave},
	}
	for _, step := range append(steps, f.eventSteps()...) {
		if !t.Run(step.name, step.run) {
			t.Fatalf("%s failed; the later steps depend on it", step.name)
		}
	}
}

// health checks GET /api/v1/health through the HTTPS listener, the same address the
// browser uses. It must answer 200 with status ok and db ok.
func (f *roomsFlow) health(t *testing.T) {
	r := f.stack.newRoomsBrowser(t).call(t, http.MethodGet, pathHealth, nil, http.StatusOK)
	requireHealthOK(t, r)
}

// createRoom is AC-R001: the creator gets HTTP 201 with the room, as its creator and
// its only member, and the room is in the creator's list.
func (f *roomsFlow) createRoom(t *testing.T) {
	f.creator = newRunAccount(t)
	f.creatorB = f.stack.newRoomsBrowser(t)
	f.creatorB.register(t, f.creator)

	r := f.creatorB.call(t, http.MethodPost, pathRooms, map[string]string{"name": f.betaName}, http.StatusCreated)
	f.beta = decodeBody[roomBody](t, r)
	requireRoom(t, f.beta, f.betaName, roleCreator, 1)

	requireRoom(t, findRoom(t, listRooms(t, f.creatorB), f.beta.ID), f.betaName, roleCreator, 1)
}

// createLink is AC-R002: the creator gets HTTP 201 with the link, its token has the
// right form and it expires after the 7-day lifetime. The room page shows that a link
// is active, and it does not show the link (REQ-R055).
func (f *roomsFlow) createLink(t *testing.T) {
	r := f.creatorB.call(t, http.MethodPut, invitationPath(f.beta.ID), nil, http.StatusCreated)
	created := decodeBody[createdLinkBody](t, r)
	f.token = tokenOf(t, created.URL)

	now := time.Now()
	const slack = time.Hour
	if created.ExpiresAt.Before(now.Add(invitationLifetime-slack)) ||
		created.ExpiresAt.After(now.Add(invitationLifetime+slack)) {
		t.Fatalf("expiresAt = %s, want about 7 days from now (%s)", created.ExpiresAt, now)
	}

	page := f.creatorB.call(t, http.MethodGet, roomPath(f.beta.ID), nil, http.StatusOK)
	if p := decodeBody[roomPageBody](t, page); p.Invitation == nil || !p.Invitation.Active {
		t.Fatalf("room page invitation = %+v, want an active link; body: %s", p.Invitation, page.body)
	}
	if strings.Contains(string(page.body), f.token) {
		t.Fatalf("the room page shows the link again (REQ-R055): %s", page.body)
	}
}

// joinByLink is AC-R004, with the visitor shape of AC-R005 at the API level. A visitor
// who is not signed in gets 401 unauthenticated and no room name. After the visitor
// logs in, the link is checked (R10, not a member) and then joined (R11, joined true).
func (f *roomsFlow) joinByLink(t *testing.T) {
	f.joiner = newRunAccount(t)
	f.joinerB = f.stack.newRoomsBrowser(t)
	f.joinerB.register(t, f.joiner)

	visitor := f.stack.newRoomsBrowser(t)
	refused := visitor.call(t, http.MethodPost, pathInvitationCheck, tokenRequest(f.token), http.StatusUnauthorized)
	requireError(t, refused, "unauthenticated", "")
	if strings.Contains(string(refused.body), f.betaName) {
		t.Fatalf("the answer to a visitor shows the room name: %s", refused.body)
	}

	visitor.login(t, f.joiner)

	check := decodeBody[checkBody](t,
		visitor.call(t, http.MethodPost, pathInvitationCheck, tokenRequest(f.token), http.StatusOK))
	if check.RoomID != f.beta.ID || check.RoomName != f.betaName || check.IsMember {
		t.Fatalf("check = %+v, want room %d %q and isMember false", check, f.beta.ID, f.betaName)
	}

	join := decodeBody[joinBody](t,
		visitor.call(t, http.MethodPost, pathInvitationJoin, tokenRequest(f.token), http.StatusOK))
	if join.RoomID != f.beta.ID || join.RoomName != f.betaName || !join.Joined {
		t.Fatalf("join = %+v, want room %d %q and joined true", join, f.beta.ID, f.betaName)
	}

	// The joiner sees the room page as a member, and the creator sees two members.
	page := visitor.call(t, http.MethodGet, roomPath(f.beta.ID), nil, http.StatusOK)
	if p := decodeBody[roomPageBody](t, page); p.Role != roleMember || len(p.Members) != 2 {
		t.Fatalf("room page = role %q with %d members, want role member and 2 members", p.Role, len(p.Members))
	}
	requireRoom(t, findRoom(t, listRooms(t, f.creatorB), f.beta.ID), f.betaName, roleCreator, 2)
}

// twoRooms is AC-R006 with the order check: the joiner creates a second room, and the
// list has both rooms, each with its role and member count, sorted by name (REQ-R061).
func (f *roomsFlow) twoRooms(t *testing.T) {
	r := f.joinerB.call(t, http.MethodPost, pathRooms, map[string]string{"name": f.alphaName}, http.StatusCreated)
	f.alpha = decodeBody[roomBody](t, r)
	requireRoom(t, f.alpha, f.alphaName, roleCreator, 1)

	// "Alpha ..." sorts before "Beta ...".
	want := []roomBody{
		f.alpha,
		{ID: f.beta.ID, Name: f.betaName, Role: roleMember, MemberCount: 2},
	}
	if got := listRooms(t, f.joinerB); !slices.Equal(got, want) {
		t.Fatalf("rooms list = %+v, want %+v", got, want)
	}
}

// deadLink is AC-R008 for a revoked link: the creator revokes it (HTTP 204), and a
// signed-in user who is not a member gets 404 invitation_not_valid at the check (R10).
// The join (R11) gives the same answer, and no membership is created.
func (f *roomsFlow) deadLink(t *testing.T) {
	f.outsider = newRunAccount(t)
	f.outsiderB = f.stack.newRoomsBrowser(t)
	f.outsiderB.register(t, f.outsider)

	f.creatorB.call(t, http.MethodDelete, invitationPath(f.beta.ID), nil, http.StatusNoContent)

	check := f.outsiderB.call(t, http.MethodPost, pathInvitationCheck, tokenRequest(f.token), http.StatusNotFound)
	requireError(t, check, "invitation_not_valid", "")

	join := f.outsiderB.call(t, http.MethodPost, pathInvitationJoin, tokenRequest(f.token), http.StatusNotFound)
	requireError(t, join, "invitation_not_valid", "")

	if got := listRooms(t, f.outsiderB); len(got) != 0 {
		t.Fatalf("a refused link created a membership: %+v", got)
	}

	page := f.creatorB.call(t, http.MethodGet, roomPath(f.beta.ID), nil, http.StatusOK)
	if p := decodeBody[roomPageBody](t, page); p.Invitation == nil || p.Invitation.Active {
		t.Fatalf("room page invitation = %+v, want no active link after the revoke; body: %s", p.Invitation, page.body)
	}
}

// leave is AC-R012: the joiner leaves the room with HTTP 204, and the room is no
// longer in the joiner's list. The room page of the room is then 404 for the joiner,
// because a non-member cannot see the room (AC-R028).
func (f *roomsFlow) leave(t *testing.T) {
	f.joinerB.call(t, http.MethodPost, leavePath(f.beta.ID), nil, http.StatusNoContent)

	want := []roomBody{f.alpha}
	if got := listRooms(t, f.joinerB); !slices.Equal(got, want) {
		t.Fatalf("rooms list after leaving = %+v, want %+v", got, want)
	}

	gone := f.joinerB.call(t, http.MethodGet, roomPath(f.beta.ID), nil, http.StatusNotFound)
	requireError(t, gone, "not_found", "")
}
