package events_test

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// testNow is the application clock of the unit tests. It is on a minute boundary, so
// a time equal to testNow counts as passed (REQ-E014; OQ-E48 (a)).
var testNow = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

// User and room IDs of the fake store. newFakeStore adds the accounts, all active, and
// makes the first five members of roomLive. outsider is not a member.
const (
	roomLive     int64 = 10
	userCreator  int64 = 1
	userAnna     int64 = 2
	userBen      int64 = 3
	userCara     int64 = 4
	userDan      int64 = 5
	userOutsider int64 = 6
)

// errBoom is the failure a fault injects into the fake store.
var errBoom = errors.New("boom")

// fakeUser is an account. active is false once the account is soft-deleted (REQ-E032).
type fakeUser struct {
	login   string
	name    string
	surname string
	active  bool
}

// fakeEvent is a stored event row. deleted is set by an event delete (REQ-E038). eventType is
// empty and teamSize is 0 for an event with no type (REQ-T014, REQ-T017).
type fakeEvent struct {
	id        int64
	roomID    int64
	name      string
	startsAt  time.Time
	maximum   int
	createdAt time.Time
	deleted   bool
	eventType events.EventType
	teamSize  int
}

// fakeDraw is a stored draw row (REQ-T029). fakeDrawMember is one of its member rows.
type fakeDraw struct {
	id      int64
	eventID int64
	drawnBy int64
	drawnAt time.Time
}

type fakeDrawMember struct {
	drawID int64
	userID int64
	team   string
}

// fakeResult is a stored result row (REQ-M030). team is empty for a clear.
type fakeResult struct {
	id         int64
	eventID    int64
	drawID     int64
	team       events.Team
	declaredBy int64
	declaredAt time.Time
}

// fakePart is a participation row. ended is true when ended_at is set.
type fakePart struct {
	eventID  int64
	userID   int64
	role     events.Role
	joinedAt time.Time
	ended    bool
	endedAt  time.Time
	reason   events.EndReason
}

type memberKey struct {
	roomID int64
	userID int64
}

// memberSince is when the accounts of newFakeStore joined roomLive. It is before every row
// that the tests seed, so those rows are counted (REQ-E081, condition (e)).
var memberSince = testNow.Add(-24 * time.Hour)

// fakeData is the state of the fake database. Its maps and slices are copied by clone,
// so a rolled-back transaction leaves the state as it was. members holds the active room
// membership of each user, with the time it was joined (REQ-E081, condition (e)).
type fakeData struct {
	users        map[int64]fakeUser
	rooms        map[int64]bool
	members      map[memberKey]time.Time
	events       []fakeEvent
	parts        []fakePart
	draws        []fakeDraw
	drawMembers  []fakeDrawMember
	results      []fakeResult
	lastEventID  int64
	lastDrawID   int64
	lastResultID int64
}

func (d fakeData) clone() fakeData {
	return fakeData{
		users:        maps.Clone(d.users),
		rooms:        maps.Clone(d.rooms),
		members:      maps.Clone(d.members),
		events:       slices.Clone(d.events),
		parts:        slices.Clone(d.parts),
		draws:        slices.Clone(d.draws),
		drawMembers:  slices.Clone(d.drawMembers),
		results:      slices.Clone(d.results),
		lastEventID:  d.lastEventID,
		lastDrawID:   d.lastDrawID,
		lastResultID: d.lastResultID,
	}
}

// fakeStore is an in-memory Store. InTx rolls the data back when fn returns an error.
// The locks of the real store are not modelled: the tests run one action at a time. ops
// records the calls of LockEvent, InsertDraw and InsertResult in order, so that a test can check
// when the clock is read (REQ-T029, REQ-M074); it is not rolled back.
type fakeStore struct {
	data   fakeData
	faults map[string]error
	ops    []string
}

// newFakeStore returns a store with the accounts of the constants, roomLive, and its
// first five accounts as members.
func newFakeStore() *fakeStore {
	f := &fakeStore{
		data: fakeData{
			users:   map[int64]fakeUser{},
			rooms:   map[int64]bool{roomLive: true},
			members: map[memberKey]time.Time{},
		},
		faults: map[string]error{},
	}
	logins := map[int64]string{
		userCreator:  "creator",
		userAnna:     "anna",
		userBen:      "ben",
		userCara:     "cara",
		userDan:      "dan",
		userOutsider: "outsider",
	}
	for id, login := range logins {
		f.data.users[id] = fakeUser{login: login, name: "first-" + login, surname: "last-" + login, active: true}
	}
	for _, id := range []int64{userCreator, userAnna, userBen, userCara, userDan} {
		f.data.members[memberKey{roomID: roomLive, userID: id}] = memberSince
	}
	return f
}

// InTx runs fn against the data. When fn returns an error, the data goes back to its state
// before fn, so a failed action changes nothing (REQ-E074).
func (f *fakeStore) InTx(_ context.Context, fn func(events.Tx) error) error {
	saved := f.data.clone()
	if err := fn(fakeTx{store: f}); err != nil {
		f.data = saved
		return err
	}
	return nil
}

// fault makes the Tx method op return err, to test a failure.
func (f *fakeStore) fault(op string, err error) {
	f.faults[op] = err
}

// seedEvent adds a live event in roomLive, created at testNow, with its creator's active
// participation row, and returns its ID.
func (f *fakeStore) seedEvent(name string, startsAt time.Time, maximum int, creator int64) int64 {
	f.data.lastEventID++
	id := f.data.lastEventID
	f.data.events = append(f.data.events, fakeEvent{
		id: id, roomID: roomLive, name: name, startsAt: startsAt, maximum: maximum, createdAt: testNow,
	})
	f.data.parts = append(f.data.parts, fakePart{eventID: id, userID: creator, role: events.RoleCreator, joinedAt: testNow})
	return id
}

// seedMatch adds a live football match in roomLive with the team size, created at testNow,
// with its creator's active participation row, and returns its ID (REQ-T014 to REQ-T016).
func (f *fakeStore) seedMatch(name string, startsAt time.Time, maximum, teamSize int, creator int64) int64 {
	id := f.seedEvent(name, startsAt, maximum, creator)
	e := &f.data.events[len(f.data.events)-1]
	e.eventType, e.teamSize = events.TypeFootballMatch, teamSize
	return id
}

// seedDraw adds a draw of eventID by its creator at drawnAt, with the two teams, and returns its
// ID. IDs are handed out in insertion order, as the identity column does (REQ-T029).
func (f *fakeStore) seedDraw(eventID int64, drawnAt time.Time, teamA, teamB []int64) int64 {
	f.data.lastDrawID++
	id := f.data.lastDrawID
	f.data.draws = append(f.data.draws, fakeDraw{id: id, eventID: eventID, drawnBy: userCreator, drawnAt: drawnAt})
	for _, u := range teamA {
		f.data.drawMembers = append(f.data.drawMembers, fakeDrawMember{drawID: id, userID: u, team: "A"})
	}
	for _, u := range teamB {
		f.data.drawMembers = append(f.data.drawMembers, fakeDrawMember{drawID: id, userID: u, team: "B"})
	}
	return id
}

// drawsOf returns the stored draws of eventID, in insertion order.
func (f *fakeStore) drawsOf(eventID int64) []fakeDraw {
	var out []fakeDraw
	for _, d := range f.data.draws {
		if d.eventID == eventID {
			out = append(out, d)
		}
	}
	return out
}

// membersOf returns the stored member rows of drawID, of team A or B, in insertion order.
func (f *fakeStore) membersOf(drawID int64, team string) []int64 {
	var out []int64
	for _, m := range f.data.drawMembers {
		if m.drawID == drawID && m.team == team {
			out = append(out, m.userID)
		}
	}
	return out
}

// seedResult adds a result row of eventID for drawID by its creator at testNow, and returns its
// ID. An empty team is a clear. IDs are handed out in insertion order, as the identity column
// does (REQ-M030).
func (f *fakeStore) seedResult(eventID, drawID int64, team events.Team) int64 {
	f.data.lastResultID++
	f.data.results = append(f.data.results, fakeResult{
		id: f.data.lastResultID, eventID: eventID, drawID: drawID, team: team, declaredBy: userCreator, declaredAt: testNow,
	})
	return f.data.lastResultID
}

// resultsOf returns the stored result rows of eventID, in insertion order.
func (f *fakeStore) resultsOf(eventID int64) []fakeResult {
	var out []fakeResult
	for _, r := range f.data.results {
		if r.eventID == eventID {
			out = append(out, r)
		}
	}
	return out
}

// seedJoin adds an active participant row of eventID that joined at joinedAt.
func (f *fakeStore) seedJoin(eventID, userID int64, joinedAt time.Time) {
	f.data.parts = append(f.data.parts, fakePart{eventID: eventID, userID: userID, role: events.RoleParticipant, joinedAt: joinedAt})
}

// seedEnded adds a participant row of eventID that ended at testNow with reason.
func (f *fakeStore) seedEnded(eventID, userID int64, reason events.EndReason) {
	f.data.parts = append(f.data.parts, fakePart{
		eventID: eventID, userID: userID, role: events.RoleParticipant, joinedAt: testNow.Add(-time.Hour),
		ended: true, endedAt: testNow, reason: reason,
	})
}

// seedRow adds a participant row of eventID that joined at joinedAt, in insertion order. An
// empty reason leaves the row open; any other reason ends it at testNow (REQ-E077).
func (f *fakeStore) seedRow(eventID, userID int64, joinedAt time.Time, reason events.EndReason) {
	p := fakePart{eventID: eventID, userID: userID, role: events.RoleParticipant, joinedAt: joinedAt}
	if reason != "" {
		p.ended, p.endedAt, p.reason = true, testNow, reason
	}
	f.data.parts = append(f.data.parts, p)
}

// softDeleteUser marks the account as soft-deleted (auth REQ-020).
func (f *fakeStore) softDeleteUser(userID int64) {
	u := f.data.users[userID]
	u.active = false
	f.data.users[userID] = u
}

// setMember sets whether userID has an active membership of roomLive. An active membership
// was joined at memberSince. A room leave or removal only ends the membership: it writes no
// event row (REQ-E028, REQ-E029).
func (f *fakeStore) setMember(userID int64, active bool) {
	key := memberKey{roomID: roomLive, userID: userID}
	if !active {
		delete(f.data.members, key)
		return
	}
	f.data.members[key] = memberSince
}

// joinRoom starts an active membership of userID in roomLive at at, as a rejoin does after
// an earlier membership ended (REQ-E081, condition (e)).
func (f *fakeStore) joinRoom(userID int64, at time.Time) {
	f.data.members[memberKey{roomID: roomLive, userID: userID}] = at
}

// isMember reports whether userID has an active membership of roomLive.
func (f *fakeStore) isMember(userID int64) bool {
	_, ok := f.data.members[memberKey{roomID: roomLive, userID: userID}]
	return ok
}

// event returns the stored row of eventID, deleted or not.
func (f *fakeStore) event(eventID int64) (fakeEvent, bool) {
	for _, e := range f.data.events {
		if e.id == eventID {
			return e, true
		}
	}
	return fakeEvent{}, false
}

// rowsOf returns every participation row of the user in the event, ended or not, in
// insertion order.
func (f *fakeStore) rowsOf(eventID, userID int64) []fakePart {
	var out []fakePart
	for _, p := range f.data.parts {
		if p.eventID == eventID && p.userID == userID {
			out = append(out, p)
		}
	}
	return out
}

// fakeTx is the transaction of fakeStore. It is valid only inside InTx.
type fakeTx struct {
	store *fakeStore
}

// fault returns the error set for op, if any.
func (t fakeTx) fault(op string) error {
	return t.store.faults[op]
}

func (t fakeTx) d() *fakeData {
	return &t.store.data
}

// eventIndex returns the index of the live event eventID in roomID, or -1.
func (t fakeTx) eventIndex(roomID, eventID int64) int {
	for i, e := range t.d().events {
		if e.id == eventID && e.roomID == roomID && !e.deleted {
			return i
		}
	}
	return -1
}

// userActive reports whether the account exists and is not soft-deleted.
func (t fakeTx) userActive(userID int64) bool {
	return t.d().users[userID].active
}

// eventRoom returns the room of the event row eventID, or 0 when there is none.
func (t fakeTx) eventRoom(eventID int64) int64 {
	for _, e := range t.d().events {
		if e.id == eventID {
			return e.roomID
		}
	}
	return 0
}

// counted reports whether the participation row p is a counted participation (REQ-E081): the
// row is open; the account is not soft-deleted; the room is live; the user has an active room
// membership; and the row was joined no earlier than that membership.
func (t fakeTx) counted(p fakePart) bool {
	if p.ended || !t.userActive(p.userID) {
		return false
	}
	roomID := t.eventRoom(p.eventID)
	if !t.d().rooms[roomID] {
		return false
	}
	since, member := t.d().members[memberKey{roomID: roomID, userID: p.userID}]
	return member && !p.joinedAt.Before(since)
}

// seats counts the counted participations of eventID (REQ-E081, REQ-E006).
func (t fakeTx) seats(eventID int64) int {
	n := 0
	for _, p := range t.d().parts {
		if p.eventID == eventID && t.counted(p) {
			n++
		}
	}
	return n
}

// view returns the event at index i with its seat count.
func (t fakeTx) view(i int) events.Event {
	e := t.d().events[i]
	return events.Event{
		ID: e.id, RoomID: e.roomID, Name: e.name, StartsAt: e.startsAt,
		MaximumUsers: e.maximum, ParticipantCount: t.seats(e.id),
		Type: e.eventType, TeamSize: e.teamSize,
	}
}

// countedIndex returns the index of the counted participation of userID in eventID, or -1.
func (t fakeTx) countedIndex(eventID, userID int64) int {
	for i, p := range t.d().parts {
		if p.eventID == eventID && p.userID == userID && t.counted(p) {
			return i
		}
	}
	return -1
}

// openIndex returns the index of the open row (ended_at null) of userID in eventID, whatever
// its account or membership, or -1. The database allows one such row (REQ-E023).
func (t fakeTx) openIndex(eventID, userID int64) int {
	for i, p := range t.d().parts {
		if p.eventID == eventID && p.userID == userID && !p.ended {
			return i
		}
	}
	return -1
}

func (t fakeTx) ActiveMember(_ context.Context, roomID, userID int64) error {
	d := t.d()
	_, member := d.members[memberKey{roomID: roomID, userID: userID}]
	if !d.rooms[roomID] || !member || !t.userActive(userID) {
		return events.ErrNotFound
	}
	return nil
}

func (t fakeTx) Event(_ context.Context, roomID, eventID int64) (events.Event, error) {
	i := t.eventIndex(roomID, eventID)
	if i < 0 {
		return events.Event{}, events.ErrNotFound
	}
	return t.view(i), nil
}

func (t fakeTx) LockEvent(ctx context.Context, roomID, eventID int64) (events.Event, error) {
	t.store.ops = append(t.store.ops, "LockEvent")
	return t.Event(ctx, roomID, eventID)
}

func (t fakeTx) CountedParticipation(_ context.Context, eventID, userID int64) (events.Participation, error) {
	i := t.countedIndex(eventID, userID)
	if i < 0 {
		return events.Participation{}, events.ErrNotFound
	}
	p := t.d().parts[i]
	return events.Participation{EventID: p.eventID, UserID: p.userID, Role: p.role, JoinedAt: p.joinedAt}, nil
}

func (t fakeTx) Removed(_ context.Context, eventID, userID int64) (bool, error) {
	for _, p := range t.d().parts {
		if p.eventID == eventID && p.userID == userID && p.reason == events.EndRemoved {
			return true, nil
		}
	}
	return false, nil
}

// LatestEndReason returns the end reason of the row of userID in eventID with the latest
// joined_at. A tie goes to the row inserted later, as the store orders by ID too. It returns
// an empty reason for an open row, and ErrNotFound when the user has no row.
func (t fakeTx) LatestEndReason(_ context.Context, eventID, userID int64) (events.EndReason, error) {
	latest := -1
	for i, p := range t.d().parts {
		if p.eventID != eventID || p.userID != userID {
			continue
		}
		if latest < 0 || !p.joinedAt.Before(t.d().parts[latest].joinedAt) {
			latest = i
		}
	}
	if latest < 0 {
		return "", events.ErrNotFound
	}
	return t.d().parts[latest].reason, nil
}

func (t fakeTx) Seats(_ context.Context, eventID int64) (int, error) {
	return t.seats(eventID), nil
}

func (t fakeTx) Participants(_ context.Context, eventID int64) ([]events.Participant, error) {
	var out []events.Participant
	var joined []fakePart
	for _, p := range t.d().parts {
		if p.eventID == eventID && t.counted(p) {
			joined = append(joined, p)
		}
	}
	slices.SortFunc(joined, func(a, b fakePart) int {
		if c := cmp.Compare(rank(a.role), rank(b.role)); c != 0 {
			return c
		}
		if c := a.joinedAt.Compare(b.joinedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.userID, b.userID)
	})
	for _, p := range joined {
		u := t.d().users[p.userID]
		out = append(out, events.Participant{UserID: p.userID, Login: u.login, Name: u.name, Surname: u.surname, Role: p.role})
	}
	return out, nil
}

// rank orders the creator before the other roles (REQ-E067).
func rank(r events.Role) int {
	if r == events.RoleCreator {
		return 0
	}
	return 1
}

func (t fakeTx) Events(_ context.Context, roomID int64) ([]events.Event, error) {
	var idx []int
	for i, e := range t.d().events {
		if e.roomID == roomID && !e.deleted {
			idx = append(idx, i)
		}
	}
	slices.SortFunc(idx, func(a, b int) int {
		ea, eb := t.d().events[a], t.d().events[b]
		if c := ea.startsAt.Compare(eb.startsAt); c != 0 {
			return c
		}
		return cmp.Compare(ea.id, eb.id)
	})
	out := []events.Event{}
	for _, i := range idx {
		out = append(out, t.view(i))
	}
	return out, nil
}

func (t fakeTx) InsertEvent(_ context.Context, in events.NewEvent) (int64, error) {
	if err := t.fault("InsertEvent"); err != nil {
		return 0, err
	}
	d := t.d()
	d.lastEventID++
	d.events = append(d.events, fakeEvent{
		id: d.lastEventID, roomID: in.RoomID, name: in.Name, startsAt: in.StartsAt,
		maximum: in.MaximumUsers, createdAt: in.CreatedAt, eventType: in.Type, teamSize: in.TeamSize,
	})
	return d.lastEventID, nil
}

func (t fakeTx) InsertParticipation(_ context.Context, p events.Participation) error {
	if err := t.fault("InsertParticipation"); err != nil {
		return err
	}
	if t.openIndex(p.EventID, p.UserID) >= 0 {
		return errors.New("fake: a second open participation of one user and event (REQ-E023)")
	}
	t.d().parts = append(t.d().parts, fakePart{eventID: p.EventID, userID: p.UserID, role: p.Role, joinedAt: p.JoinedAt})
	return nil
}

func (t fakeTx) UpdateEvent(_ context.Context, e events.Event) error {
	i := t.eventIndex(e.RoomID, e.ID)
	if i < 0 {
		return events.ErrNotFound
	}
	d := t.d()
	d.events[i].name = e.Name
	d.events[i].startsAt = e.StartsAt
	d.events[i].maximum = e.MaximumUsers
	d.events[i].teamSize = e.TeamSize
	return nil
}

func (t fakeTx) EndParticipation(_ context.Context, eventID, userID int64, at time.Time, reason events.EndReason) error {
	i := t.countedIndex(eventID, userID)
	if i < 0 {
		return events.ErrNotFound
	}
	p := &t.d().parts[i]
	p.ended, p.endedAt, p.reason = true, at, reason
	return nil
}

// EndUncountedParticipation ends the open rows of userID in eventID that are not counted, of
// an account that is not soft-deleted, with reason (REQ-E082). Soft-deleted accounts keep their
// rows (REQ-E032).
func (t fakeTx) EndUncountedParticipation(_ context.Context, eventID, userID int64, at time.Time, reason events.EndReason) error {
	d := t.d()
	for i := range d.parts {
		p := d.parts[i]
		if p.eventID == eventID && p.userID == userID && !p.ended && t.userActive(userID) && !t.counted(p) {
			d.parts[i].ended, d.parts[i].endedAt, d.parts[i].reason = true, at, reason
		}
	}
	return nil
}

func (t fakeTx) EndOpenParticipations(_ context.Context, eventID int64, at time.Time, reason events.EndReason) error {
	if err := t.fault("EndOpenParticipations"); err != nil {
		return err
	}
	d := t.d()
	for i := range d.parts {
		if d.parts[i].eventID == eventID && !d.parts[i].ended && t.userActive(d.parts[i].userID) {
			d.parts[i].ended, d.parts[i].endedAt, d.parts[i].reason = true, at, reason
		}
	}
	return nil
}

func (t fakeTx) HideEvent(_ context.Context, eventID int64, _ time.Time) error {
	d := t.d()
	for i := range d.events {
		if d.events[i].id == eventID && !d.events[i].deleted {
			d.events[i].deleted = true
			return nil
		}
	}
	return events.ErrNotFound
}

// InsertDraw stores the draw and one member row per selected user. Like the database, it refuses
// a user twice in one draw (event_team_draw_members_draw_id_user_id_key).
func (t fakeTx) InsertDraw(_ context.Context, in events.NewDraw) (int64, error) {
	t.store.ops = append(t.store.ops, "InsertDraw")
	if err := t.fault("InsertDraw"); err != nil {
		return 0, err
	}
	d := t.d()
	d.lastDrawID++
	id := d.lastDrawID
	d.draws = append(d.draws, fakeDraw{id: id, eventID: in.EventID, drawnBy: in.DrawnBy, drawnAt: in.DrawnAt})
	seen := map[int64]bool{}
	for team, ids := range map[string][]int64{"A": in.TeamA, "B": in.TeamB} {
		for _, u := range ids {
			if seen[u] {
				return 0, errors.New("fake: a user twice in one draw")
			}
			seen[u] = true
			d.drawMembers = append(d.drawMembers, fakeDrawMember{drawID: id, userID: u, team: team})
		}
	}
	return id, nil
}

// LatestDrawID returns the highest draw ID of eventID (REQ-T029).
func (t fakeTx) LatestDrawID(_ context.Context, eventID int64) (int64, error) {
	var latest int64
	for _, d := range t.d().draws {
		if d.eventID == eventID && d.id > latest {
			latest = d.id
		}
	}
	if latest == 0 {
		return 0, events.ErrNotFound
	}
	return latest, nil
}

// Draw returns the draw with its teams: members of soft-deleted accounts are left out, InEvent
// is a counted participation now, and each team is sorted by name, surname, user ID (REQ-T030,
// REQ-T032).
func (t fakeTx) Draw(_ context.Context, drawID int64) (events.Draw, error) {
	if err := t.fault("Draw"); err != nil {
		return events.Draw{}, err
	}
	i := slices.IndexFunc(t.d().draws, func(d fakeDraw) bool { return d.id == drawID })
	if i < 0 {
		return events.Draw{}, events.ErrNotFound
	}
	row := t.d().draws[i]
	out := events.Draw{ID: row.id, DrawnAt: row.drawnAt}
	for _, m := range t.d().drawMembers {
		if m.drawID != drawID || !t.userActive(m.userID) {
			continue
		}
		u := t.d().users[m.userID]
		member := events.DrawMember{
			UserID: m.userID, Login: u.login, Name: u.name, Surname: u.surname,
			InEvent: t.countedIndex(row.eventID, m.userID) >= 0,
		}
		if m.team == "A" {
			out.TeamA = append(out.TeamA, member)
		} else {
			out.TeamB = append(out.TeamB, member)
		}
	}
	byName := func(a, b events.DrawMember) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Surname, b.Surname), cmp.Compare(a.UserID, b.UserID))
	}
	slices.SortFunc(out.TeamA, byName)
	slices.SortFunc(out.TeamB, byName)
	return out, nil
}

// LatestResult returns the result row of eventID with the highest ID, a clear included (REQ-M030).
func (t fakeTx) LatestResult(_ context.Context, eventID int64) (events.Result, error) {
	if err := t.fault("LatestResult"); err != nil {
		return events.Result{}, err
	}
	var latest *fakeResult
	for i, r := range t.d().results {
		if r.eventID == eventID && (latest == nil || r.id > latest.id) {
			latest = &t.d().results[i]
		}
	}
	if latest == nil {
		return events.Result{}, events.ErrNotFound
	}
	return events.Result{ID: latest.id, DrawID: latest.drawID, WinningTeam: latest.team, DeclaredAt: latest.declaredAt}, nil
}

// InsertResult stores a result row. Like the database, it refuses a team other than A, B or none
// (event_match_results_winning_team_check), and a draw or an event that does not exist (the
// foreign keys). It does not check that the draw belongs to the event: no database rule does.
func (t fakeTx) InsertResult(_ context.Context, in events.NewResult) (int64, error) {
	t.store.ops = append(t.store.ops, "InsertResult")
	if err := t.fault("InsertResult"); err != nil {
		return 0, err
	}
	if in.WinningTeam != "" && in.WinningTeam != events.TeamA && in.WinningTeam != events.TeamB {
		return 0, errors.New("fake: a winning team other than A or B")
	}
	if !slices.ContainsFunc(t.d().draws, func(d fakeDraw) bool { return d.id == in.DrawID }) || t.eventRoom(in.EventID) == 0 {
		return 0, errors.New("fake: a result of a missing draw or event")
	}
	d := t.d()
	d.lastResultID++
	d.results = append(d.results, fakeResult{
		id: d.lastResultID, eventID: in.EventID, drawID: in.DrawID, team: in.WinningTeam,
		declaredBy: in.DeclaredBy, declaredAt: in.DeclaredAt,
	})
	return d.lastResultID, nil
}

// Points counts, for each user, the football matches of roomID that are not deleted and whose
// latest result row names a team of its draw with the user in it (the points), and those whose
// latest result row names a team and whose draw has the user in either team (the appearances). It
// lists every active member of the room with both counts (REQ-M040 to REQ-M044, REQ-M051,
// REQ-PS010 to REQ-PS014). The order is points, highest first, then name, surname and user ID; the
// fake compares names by bytes, not by the collation.
func (t fakeTx) Points(ctx context.Context, roomID int64) ([]events.MemberPoints, error) {
	if err := t.fault("Points"); err != nil {
		return nil, err
	}
	won, played := map[int64]int{}, map[int64]int{}
	for _, e := range t.d().events {
		if e.roomID != roomID || e.deleted || e.eventType != events.TypeFootballMatch {
			continue
		}
		r, err := t.LatestResult(ctx, e.id)
		if errors.Is(err, events.ErrNotFound) || r.WinningTeam == "" {
			continue
		}
		for _, m := range t.d().drawMembers {
			if m.drawID != r.DrawID {
				continue
			}
			played[m.userID]++
			if m.team == string(r.WinningTeam) {
				won[m.userID]++
			}
		}
	}
	out := []events.MemberPoints{}
	if !t.d().rooms[roomID] {
		return out, nil
	}
	for key := range t.d().members {
		u := t.d().users[key.userID]
		if key.roomID != roomID || !u.active {
			continue
		}
		out = append(out, events.MemberPoints{
			UserID: key.userID, Login: u.login, Name: u.name, Surname: u.surname,
			Points: won[key.userID], Appearances: played[key.userID],
		})
	}
	slices.SortFunc(out, func(a, b events.MemberPoints) int {
		return cmp.Or(cmp.Compare(b.Points, a.Points), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Surname, b.Surname), cmp.Compare(a.UserID, b.UserID))
	})
	return out, nil
}

// recordingLog is the ActionLogger of the unit tests. It keeps every entry in order.
type recordingLog struct {
	entries []events.ActionEntry
}

// LogAction keeps the entry.
func (l *recordingLog) LogAction(_ context.Context, e events.ActionEntry) {
	l.entries = append(l.entries, e)
}

// newService returns a service on store with the clock at at, and the log it writes to.
func newService(store *fakeStore, at time.Time) (*events.Service, *recordingLog) {
	log := &recordingLog{}
	clock := func() time.Time { return at }
	return events.NewService(store, clock, log), log
}

// requireActions fails the test unless the log holds exactly the wanted actions, in order.
func requireActions(t *testing.T, log *recordingLog, want ...events.Action) {
	t.Helper()
	var got []events.Action
	for _, e := range log.entries {
		got = append(got, e.Action)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("logged actions = %v, want %v", got, want)
	}
}
