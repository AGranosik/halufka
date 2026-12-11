//go:build integration

package events_test

import (
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// matchStart is the start time of the football matches that createMatch creates (matchStartsAt).
var matchStart = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

// testClock is an application clock that a test moves. It is safe for concurrent use.
type testClock struct{ ns atomic.Int64 }

func newTestClock(at time.Time) *testClock {
	c := &testClock{}
	c.set(at)
	return c
}

func (c *testClock) set(at time.Time) { c.ns.Store(at.UnixNano()) }

func (c *testClock) now() time.Time { return time.Unix(0, c.ns.Load()).UTC() }

// requireMemberPoints fails the test unless the points list of roomID that reader gets through svc
// lists exactly the users of want, each with its points, and no row has points below 0 or above its
// appearances (AC-PS011).
func requireMemberPoints(t *testing.T, svc *events.Service, reader, roomID int64, want map[int64]int) {
	t.Helper()
	list, err := svc.Points(t.Context(), reader, roomID)
	if err != nil {
		t.Fatalf("Points of room %d for %d: %v", roomID, reader, err)
	}
	for _, row := range list {
		if row.Points < 0 || row.Points > row.Appearances {
			t.Fatalf("points row %+v of room %d has points outside 0 to its appearances (AC-PS011)", row, roomID)
		}
	}
	got := pointsMap(list)
	if len(got) != len(want) {
		t.Fatalf("points of room %d = %v, want %v", roomID, got, want)
	}
	for id, p := range want {
		if n, ok := got[id]; !ok || n != p {
			t.Fatalf("points of room %d = %v, want %v", roomID, got, want)
		}
	}
}

// requireMemberAppearances fails the test unless the points list of roomID that reader gets through
// svc lists exactly the users of want, each with its appearances (REQ-PS010, REQ-PS050).
func requireMemberAppearances(t *testing.T, svc *events.Service, reader, roomID int64, want map[int64]int) {
	t.Helper()
	list, err := svc.Points(t.Context(), reader, roomID)
	if err != nil {
		t.Fatalf("Points of room %d for %d: %v", roomID, reader, err)
	}
	requireCounts(t, fmt.Sprintf("appearances of room %d", roomID), appearancesMap(list), want)
}

// teamPoints returns the points map that gives each user of winners 1 and each user of others 0.
// With the players of a draw as winners, it is also the appearances map of one match.
func teamPoints(winners, others []int64) map[int64]int {
	out := map[int64]int{}
	for _, u := range winners {
		out[u] = 1
	}
	for _, u := range others {
		out[u] = 0
	}
	return out
}

// resultLines returns the declare_result and clear_result entries of log, in order.
func resultLines(log *recordingLog) []events.ActionEntry {
	var out []events.ActionEntry
	for _, e := range log.entries {
		if e.Action == events.ActionDeclareResult || e.Action == events.ActionClearResult {
			out = append(out, e)
		}
	}
	return out
}

// requirePageResult fails the test unless the event page of eventID that viewer reads has the
// result want (nil for none) and, with a result, the draw it names as its latest draw (REQ-M070).
func requirePageResult(t *testing.T, svc *events.Service, viewer, roomID, eventID int64, want *events.Result) {
	t.Helper()
	page, err := svc.Page(t.Context(), viewer, roomID, eventID)
	if err != nil {
		t.Fatalf("Page for %d: %v", viewer, err)
	}
	if want == nil {
		if page.Result != nil {
			t.Fatalf("Page result for %d = %+v, want none", viewer, page.Result)
		}
		return
	}
	got := page.Result
	if got == nil || got.ID != want.ID || got.DrawID != want.DrawID || got.WinningTeam != want.WinningTeam || !got.DeclaredAt.Equal(want.DeclaredAt) {
		t.Fatalf("Page result for %d = %+v, want %+v", viewer, got, want)
	}
	if page.LatestDraw == nil || page.LatestDraw.ID != want.DrawID {
		t.Fatalf("Page latest draw for %d = %+v, want draw %d, the one the result names", viewer, page.LatestDraw, want.DrawID)
	}
}

// TestMatchResultFlowOnPostgres runs the result of a football match through the service and the real
// store: a refusal before the time, a declaration at the start minute, the page and the points, a
// request that changes nothing, the blocked draw and time change, a change, a clear, a new draw, and
// the delete of the match (AC-M001, AC-M004, AC-M007 to AC-M010, AC-M012, AC-M016, AC-M021).
func TestMatchResultFlowOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 4)
	ctx := t.Context()
	clock := newTestClock(dbNow)
	log := &recordingLog{}
	svc := events.NewService(events.NewPostgresStore(pool), clock.now, log)
	creator := insertUser(t, pool, 4000)
	p1, p2, p3 := insertUser(t, pool, 4001), insertUser(t, pool, 4002), insertUser(t, pool, 4003)
	viewer := insertUser(t, pool, 4004)
	room := seedRoom(t, pool, "Result flow", creator, p1, p2, p3, viewer)
	match := createMatch(t, svc, creator, room, 4, 4)
	joinAll(t, svc, room, match.ID, p1, p2, p3)
	d1, err := svc.Draw(ctx, creator, room, match.ID, drawOf(creator, p1, p2, p3))
	if err != nil {
		t.Fatalf("Draw: %v", err)
	}
	teamA, teamB := memberIDs(d1.TeamA), memberIDs(d1.TeamB)

	// AC-M004: one second before the start minute, the match has not finished.
	clock.set(matchStart.Add(-time.Second))
	if _, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, strPtr("A"))); !errors.Is(err, events.ErrEventNotFinished) {
		t.Fatalf("SetResult before the time error = %v, want ErrEventNotFinished", err)
	}
	if rows := resultsOn(t, pool, match.ID); len(rows) != 0 {
		t.Fatalf("result rows after the refusal = %+v, want none", rows)
	}

	// AC-M001, AC-M004: at the start minute the declaration is stored with the clock time.
	declaredAt := matchStart.Add(30*time.Second + 123456*time.Microsecond)
	clock.set(declaredAt)
	first, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, strPtr("A")))
	if err != nil {
		t.Fatalf("SetResult at the start minute: %v", err)
	}
	requireResult(t, first, d1.ID, events.TeamA, declaredAt)
	rows := resultsOn(t, pool, match.ID)
	if len(rows) != 1 || rows[0].id != first.ID || rows[0].drawID != d1.ID || rows[0].team == nil || *rows[0].team != "A" ||
		rows[0].declaredBy != creator || !rows[0].declaredAt.Equal(declaredAt) {
		t.Fatalf("stored rows = %+v, want one row of draw %d, team A, by the creator at %v", rows, d1.ID, declaredAt)
	}
	for _, u := range []int64{creator, p3, viewer} {
		requirePageResult(t, svc, u, room, match.ID, first)
	}
	requireMemberPoints(t, svc, viewer, room, teamPoints(teamA, append(slices.Clone(teamB), viewer)))
	// AC-PS001: both teams of the draw have 1 appearance; the viewer, in no team, has 0.
	players := slices.Concat(teamA, teamB)
	requireMemberAppearances(t, svc, viewer, room, teamPoints(players, []int64{viewer}))

	// AC-M021: the same team and draw again changes nothing.
	clock.set(declaredAt.Add(time.Hour))
	again, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, strPtr("A")))
	if err != nil || again == nil || again.ID != first.ID || !again.DeclaredAt.Equal(declaredAt) {
		t.Fatalf("SetResult of the same team = %+v, %v; want the current result %+v", again, err, first)
	}
	if n := len(resultsOn(t, pool, match.ID)); n != 1 {
		t.Fatalf("result rows after a request that changes nothing = %d, want 1", n)
	}

	// AC-M007: no draw while the result exists.
	if _, err := svc.Draw(ctx, creator, room, match.ID, drawOf(creator, p1, p2, p3)); !errors.Is(err, events.ErrResultBlocksDraw) {
		t.Fatalf("Draw with a result error = %v, want ErrResultBlocksDraw", err)
	}
	if n := len(drawsOn(t, pool, match.ID)); n != 1 {
		t.Fatalf("draws after the refused draw = %d, want 1", n)
	}

	// AC-M008: a new time is refused; the stored time with a new name, and a new team size, are saved.
	edits := []struct {
		name string
		in   events.EditInput
		want error
	}{
		{"a new time in the future", events.EditInput{StartsAt: strPtr("2026-12-05T10:00:00Z")}, events.ErrResultBlocksTimeChange},
		{"a new time in the past", events.EditInput{StartsAt: strPtr("2026-12-04T09:00:00Z")}, events.ErrValidation},
		{"the stored time with a new name", events.EditInput{Name: strPtr("Renamed"), StartsAt: strPtr(matchStartsAt)}, nil},
		{"a new team size", events.EditInput{TeamSize: sentTeamSize(2)}, nil},
	}
	for _, e := range edits {
		if _, err := svc.Edit(ctx, creator, room, match.ID, e.in); !errors.Is(err, e.want) {
			t.Fatalf("Edit with %s error = %v, want %v", e.name, err, e.want)
		}
	}
	requireKind(t, pool, match.ID, "football_match", 2, 4)
	if at, err := svc.Page(ctx, p1, room, match.ID); err != nil || at.Event.Name != "Renamed" || !at.Event.StartsAt.Equal(matchStart) {
		t.Fatalf("event after the edits = %+v, %v; want the new name and the stored time", at.Event, err)
	}
	requirePageResult(t, svc, p1, room, match.ID, first)

	// AC-M009: a change moves the points to the other team, and a clear removes them.
	changed, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, strPtr("B")))
	if err != nil || changed == nil || changed.ID <= first.ID || changed.WinningTeam != events.TeamB {
		t.Fatalf("change to B = %+v, %v; want a new result of team B", changed, err)
	}
	requirePageResult(t, svc, p2, room, match.ID, changed)
	requireMemberPoints(t, svc, creator, room, teamPoints(teamB, append(slices.Clone(teamA), viewer)))
	// AC-PS002: a change keeps the appearances.
	requireMemberAppearances(t, svc, creator, room, teamPoints(players, []int64{viewer}))

	cleared, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, nil))
	if err != nil || cleared != nil {
		t.Fatalf("clear = %+v, %v; want no result", cleared, err)
	}
	requirePageResult(t, svc, p2, room, match.ID, nil)
	requireMemberPoints(t, svc, creator, room, teamPoints(nil, []int64{creator, p1, p2, p3, viewer}))
	// AC-PS002: a clear removes them.
	requireMemberAppearances(t, svc, creator, room, teamPoints(nil, []int64{creator, p1, p2, p3, viewer}))
	rows = resultsOn(t, pool, match.ID)
	if len(rows) != 3 || rows[2].team != nil || rows[2].drawID != d1.ID {
		t.Fatalf("stored rows = %+v, want A, B and a clear of draw %d", rows, d1.ID)
	}
	if again, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, nil)); err != nil || again != nil {
		t.Fatalf("second clear = %+v, %v; want no result", again, err)
	}
	if n := len(resultsOn(t, pool, match.ID)); n != 3 {
		t.Fatalf("result rows after a clear with no result = %d, want 3", n)
	}

	// AC-M007, AC-M006: after the clear a draw is stored again; the old draw is not the latest.
	d2, err := svc.Draw(ctx, creator, room, match.ID, drawOf(creator, p1))
	if err != nil {
		t.Fatalf("Draw after the clear: %v", err)
	}
	if _, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d1.ID, strPtr("A"))); !errors.Is(err, events.ErrDrawNotLatest) {
		t.Fatalf("SetResult on the old draw error = %v, want ErrDrawNotLatest", err)
	}
	final, err := svc.SetResult(ctx, creator, room, match.ID, resultOf(d2.ID, strPtr("A")))
	if err != nil {
		t.Fatalf("SetResult on the new draw: %v", err)
	}
	requirePageResult(t, svc, viewer, room, match.ID, final)
	requireMemberPoints(t, svc, creator, room, teamPoints(memberIDs(d2.TeamA), slices.Concat(memberIDs(d2.TeamB), []int64{p2, p3, viewer})))
	// Only the players of the new draw, which the result names, have an appearance (REQ-PS010).
	requireMemberAppearances(t, svc, creator, room, teamPoints(slices.Concat(memberIDs(d2.TeamA), memberIDs(d2.TeamB)), []int64{p2, p3, viewer}))

	// AC-M012: the deleted match no longer counts, and its rows are kept.
	if err := svc.Delete(ctx, creator, room, match.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	requireMemberPoints(t, svc, viewer, room, teamPoints(nil, []int64{creator, p1, p2, p3, viewer}))
	// AC-PS002: the deleted match counts for no one.
	requireMemberAppearances(t, svc, viewer, room, teamPoints(nil, []int64{creator, p1, p2, p3, viewer}))
	rows = resultsOn(t, pool, match.ID)
	if len(rows) != 4 {
		t.Fatalf("result rows after the delete = %d, want the 4 rows kept", len(rows))
	}

	// AC-M016: one line per stored row, with the row's ID and draw; no line for a refusal or a
	// request that changes nothing.
	lines := resultLines(log)
	wantActions := []events.Action{events.ActionDeclareResult, events.ActionDeclareResult, events.ActionClearResult, events.ActionDeclareResult}
	if len(lines) != len(rows) {
		t.Fatalf("result lines = %+v, want one per stored row (%d)", lines, len(rows))
	}
	for i, line := range lines {
		if line.Action != wantActions[i] || line.ResultID != rows[i].id || line.DrawID != rows[i].drawID ||
			line.UserID != creator || line.RoomID != room || line.EventID != match.ID || !line.At.Equal(rows[i].declaredAt) {
			t.Fatalf("result line %d = %+v, want %s of row %+v", i, line, wantActions[i], rows[i])
		}
	}
}

// TestMatchResultRefusalsOnPostgres covers the refusals of EV10 on the real store, in the order of
// REQ-M072 (AC-M002, AC-M003, AC-M005, AC-M006). A draw of another event is refused by the
// application under the event lock, because no database rule checks it (section 6). No refusal
// stores a row.
func TestMatchResultRefusalsOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 4)
	ctx := t.Context()
	clock := newTestClock(dbNow)
	svc := events.NewService(events.NewPostgresStore(pool), clock.now, nil)
	creator := insertUser(t, pool, 4100)
	member := insertUser(t, pool, 4101)
	anna := insertUser(t, pool, 4102)
	outsider := insertUser(t, pool, 4103)
	room := seedRoom(t, pool, "Refusals", creator, member, anna)
	other := seedRoom(t, pool, "Other room", creator)

	// drawn creates a football match of team size 2 by by, which Anna joins, and draws by and Anna.
	drawn := func(by int64) (events.Event, int64) {
		t.Helper()
		m := createMatch(t, svc, by, room, 4, 2)
		joinAll(t, svc, room, m.ID, anna)
		d, err := svc.Draw(ctx, by, room, m.ID, drawOf(by, anna))
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		return m, d.ID
	}
	match, draw := drawn(creator)
	byMember, memberDraw := drawn(member)
	undrawn := createMatch(t, svc, creator, room, 4, 2)
	deleted, deletedDraw := drawn(creator)
	if err := svc.Delete(ctx, creator, room, deleted.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	plain, err := svc.Create(ctx, creator, room, events.CreateInput{Name: "Plain", StartsAt: matchStartsAt, MaximumUsers: 4})
	if err != nil {
		t.Fatalf("Create of an event with no type: %v", err)
	}
	// The member who created byMember leaves the room: nobody can declare its result (REQ-E031).
	endMembership(t, pool, room, member, dbNow)
	clock.set(matchStart.Add(time.Minute))

	tests := []struct {
		name     string
		caller   int64
		room     int64
		event    int64
		in       events.ResultInput
		want     error
		readBody bool
	}{
		{"a non-member is not_found (AC-M003)", outsider, room, match.ID, resultOf(draw, strPtr("A")), events.ErrNotFound, false},
		{"the event creator who left the room is not_found (AC-M003)", member, room, byMember.ID, resultOf(memberDraw, strPtr("A")), events.ErrNotFound, false},
		{"the room creator on that event is not_creator: nobody can declare (REQ-E031)", creator, room, byMember.ID, resultOf(memberDraw, strPtr("A")), events.ErrNotCreator, false},
		{"a member who is not the creator is not_creator (AC-M003)", anna, room, match.ID, resultOf(draw, strPtr("A")), events.ErrNotCreator, false},
		{"the match asked in another room is not_found", creator, other, match.ID, resultOf(draw, strPtr("A")), events.ErrNotFound, false},
		{"a deleted match is not_found", creator, room, deleted.ID, resultOf(deletedDraw, strPtr("A")), events.ErrNotFound, false},
		{"a member who is not the creator of an event with no type is not_creator (AC-M005)", anna, room, plain.ID, resultOf(draw, strPtr("C")), events.ErrNotCreator, false},
		{"an event with no type is not_football_match, before the input (AC-M002, AC-M005)", creator, room, plain.ID, resultOf(draw, strPtr("C")), events.ErrResultNotFootballMatch, false},
		{"team C is validation_failed (AC-M005)", creator, room, match.ID, resultOf(draw, strPtr("C")), events.ErrValidation, true},
		{"a match with no draw is no_draw (AC-M006)", creator, room, undrawn.ID, resultOf(draw, strPtr("A")), events.ErrNoDraw, true},
		{"the latest draw of another event is draw_not_latest (C1 (a))", creator, room, match.ID, resultOf(memberDraw, strPtr("A")), events.ErrDrawNotLatest, true},
		{"a draw ID that names no draw is draw_not_latest", creator, room, match.ID, resultOf(draw+1000, strPtr("B")), events.ErrDrawNotLatest, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			read := false
			got, err := svc.SetResultFrom(ctx, tt.caller, tt.room, tt.event, func() (events.ResultInput, error) {
				read = true
				return tt.in, nil
			})
			if !errors.Is(err, tt.want) || got != nil {
				t.Fatalf("SetResultFrom = %+v, %v; want %v", got, err, tt.want)
			}
			if read != tt.readBody {
				t.Fatalf("input read = %t, want %t (REQ-M072 order)", read, tt.readBody)
			}
		})
	}
	if n := countWhere(t, pool, `SELECT count(*) FROM event_match_results`); n != 0 {
		t.Fatalf("result rows after the refusals = %d, want none", n)
	}
}

// TestPointsServiceOnPostgres covers PT1 through the service and the real store (AC-M011, AC-M014,
// REQ-M076): the order by points, then name and surname, the same list for every member, points per
// room, and who is listed after a room leave and an account delete.
func TestPointsServiceOnPostgres(t *testing.T) {
	t.Parallel()
	pool := migratedPool(t, 4)
	ctx := t.Context()
	s := events.NewPostgresStore(pool)
	clock := newTestClock(dbNow)
	svc := events.NewService(s, clock.now, nil)
	x := insertNamedUser(t, pool, 4200, "Xena", "Adams")
	y := insertNamedUser(t, pool, 4201, "Yuri", "Young")
	z := insertNamedUser(t, pool, 4202, "xena", "Brown")
	outsider := insertUser(t, pool, 4203)
	room := seedRoom(t, pool, "Points R", x, y, z)
	other := seedRoom(t, pool, "Points S", x, z)

	// declare creates a football match of roomID by x, stores a draw with the two teams, and
	// declares team A the winner after the start time.
	declare := func(roomID int64, teamA, teamB []int64) {
		t.Helper()
		clock.set(dbNow)
		m := createMatch(t, svc, x, roomID, 4, 4)
		d := storeDraw(t, s, m.ID, x, teamA, teamB)
		clock.set(matchStart.Add(time.Minute))
		if _, err := svc.SetResult(ctx, x, roomID, m.ID, resultOf(d, strPtr("A"))); err != nil {
			t.Fatalf("SetResult: %v", err)
		}
	}
	declare(room, []int64{x, z}, []int64{y})
	declare(room, []int64{z, x}, []int64{y})
	declare(other, []int64{z}, []int64{x})

	for _, reader := range []int64{x, y, z} {
		list, err := svc.Points(ctx, reader, room)
		if err != nil {
			t.Fatalf("Points for %d: %v", reader, err)
		}
		ids, points := pointsOf(list)
		if !slices.Equal(ids, []int64{x, z, y}) || !slices.Equal(points, []int{2, 2, 0}) {
			t.Fatalf("points for %d = %v with %v, want X, Z, Y with 2, 2, 0 (AC-M014)", reader, ids, points)
		}
		// Y lost both matches: 2 appearances, and the order is still by points (REQ-PS032).
		if got := appearancesOf(list); !slices.Equal(got, []int{2, 2, 2}) {
			t.Fatalf("appearances for %d = %v, want 2, 2, 2 (AC-PS004)", reader, got)
		}
		if row := list[1]; row.Login != "named"+letters(4202) || row.Name != "xena" || row.Surname != "Brown" {
			t.Fatalf("row = %+v, want Z's login, name and surname", row)
		}
	}
	requireMemberPoints(t, svc, z, other, map[int64]int{z: 1, x: 0})
	// AC-PS004: appearances add up per room.
	requireMemberAppearances(t, svc, z, other, map[int64]int{z: 1, x: 1})
	if _, err := svc.Points(ctx, outsider, room); !errors.Is(err, events.ErrNotFound) {
		t.Fatalf("Points for a non-member error = %v, want ErrNotFound", err)
	}

	endMembership(t, pool, room, y, matchStart.Add(time.Hour))
	requireMemberPoints(t, svc, z, room, map[int64]int{x: 2, z: 2})
	requireMemberAppearances(t, svc, z, room, map[int64]int{x: 2, z: 2})
	if _, err := svc.Points(ctx, y, room); !errors.Is(err, events.ErrNotFound) {
		t.Fatalf("Points for a former member error = %v, want ErrNotFound", err)
	}
	softDeleteUser(t, pool, x)
	requireMemberPoints(t, svc, z, room, map[int64]int{z: 2})
	requireMemberAppearances(t, svc, z, room, map[int64]int{z: 2})

	if _, err := pool.Exec(ctx, `UPDATE rooms SET deleted_at = now() WHERE id = $1`, other); err != nil {
		t.Fatalf("delete room: %v", err)
	}
	if _, err := svc.Points(ctx, z, other); !errors.Is(err, events.ErrNotFound) {
		t.Fatalf("Points of a deleted room error = %v, want ErrNotFound (REQ-M076)", err)
	}
}
