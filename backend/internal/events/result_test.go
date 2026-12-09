package events_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// resultOf is the EV10 input that names drawID with the team as a request sends it; a nil team
// clears the result (REQ-M071).
func resultOf(drawID int64, team *string) events.ResultInput {
	return events.ResultInput{DrawID: drawID, WinningTeam: team}
}

// finishedMatch returns a store with a football match of maximum 4 and team size 2 whose time has
// passed, with Anna as a participant and one draw: the creator in team A and Anna in team B. It
// returns the match and the draw.
func finishedMatch() (store *fakeStore, match, draw int64) {
	store = newFakeStore()
	match = store.seedMatch("Match", pastTime, 4, 2, userCreator)
	store.seedJoin(match, userAnna, testNow.Add(-2*time.Hour))
	draw = store.seedDraw(match, testNow.Add(-2*time.Hour), []int64{userCreator}, []int64{userAnna})
	return store, match, draw
}

// requireNoResultRow fails the test when eventID has a stored result row or the log has a line.
func requireNoResultRow(t *testing.T, store *fakeStore, log *recordingLog, eventID int64) {
	t.Helper()
	if rows := store.resultsOf(eventID); len(rows) != 0 {
		t.Fatalf("result rows after a refused request = %+v, want none", rows)
	}
	requireActions(t, log)
}

// requireResult fails the test unless got is a result of drawID with the team, declared at at.
func requireResult(t *testing.T, got *events.Result, drawID int64, team events.Team, at time.Time) {
	t.Helper()
	if got == nil || got.ID < 1 || got.DrawID != drawID || got.WinningTeam != team || !got.DeclaredAt.Equal(at) {
		t.Fatalf("result = %+v, want draw %d, team %s, declared at %v", got, drawID, team, at)
	}
}

func TestSetResult(t *testing.T) {
	t.Parallel()

	t.Run("the creator declares team A after the time: one row with the drawer and the clock time, one declare_result line, and every member's page shows it (AC-M001, AC-M016)", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		at := testNow.Add(30 * time.Second)
		svc, log := newService(store, at)

		got, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A")))
		if err != nil {
			t.Fatalf("SetResult: unexpected error: %v", err)
		}
		requireResult(t, got, draw, events.TeamA, at)
		rows := store.resultsOf(match)
		if len(rows) != 1 || rows[0].id != got.ID || rows[0].drawID != draw || rows[0].team != events.TeamA ||
			rows[0].declaredBy != userCreator || !rows[0].declaredAt.Equal(at) {
			t.Fatalf("stored rows = %+v, want one row of draw %d, team A, by the creator at %v", rows, draw, at)
		}
		requireActions(t, log, events.ActionDeclareResult)
		entry := log.entries[0]
		if entry.UserID != userCreator || entry.RoomID != roomLive || entry.EventID != match || entry.DrawID != draw ||
			entry.ResultID != got.ID || !entry.At.Equal(at) {
			t.Fatalf("log entry = %+v, want the user, the room, the event, the draw, the result and the time", entry)
		}
		for _, viewer := range []int64{userAnna, userBen} {
			page, err := svc.Page(t.Context(), viewer, roomLive, match)
			if err != nil || page.Result == nil || *page.Result != *got {
				t.Fatalf("Page of %d result = %+v, %v; want %+v", viewer, page.Result, err, got)
			}
			if page.LatestDraw == nil || page.LatestDraw.ID != draw {
				t.Fatalf("Page of %d latest draw = %+v, want draw %d", viewer, page.LatestDraw, draw)
			}
		}
	})

	t.Run("team B is declared as B", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		svc, _ := newService(store, testNow)

		got, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("B")))
		if err != nil {
			t.Fatalf("SetResult: unexpected error: %v", err)
		}
		requireResult(t, got, draw, events.TeamB, testNow)
	})

	t.Run("a start time equal to the clock cut to the minute counts as finished (AC-M004, REQ-M012)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		match := store.seedMatch("Match", testNow, 4, 2, userCreator)
		store.seedJoin(match, userAnna, testNow.Add(-time.Hour))
		draw := store.seedDraw(match, testNow.Add(-time.Hour), []int64{userCreator}, []int64{userAnna})
		at := testNow.Add(59 * time.Second)
		svc, _ := newService(store, at)

		got, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A")))
		if err != nil {
			t.Fatalf("SetResult at the start minute: unexpected error: %v", err)
		}
		requireResult(t, got, draw, events.TeamA, at)
	})

	t.Run("a change to the other team and a clear each store a row; every row is kept, and the page follows the latest (AC-M009, REQ-M030, REQ-M031)", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		svc, log := newService(store, testNow)

		first, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A")))
		if err != nil {
			t.Fatalf("declare A: %v", err)
		}
		changed, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("B")))
		if err != nil {
			t.Fatalf("change to B: %v", err)
		}
		requireResult(t, changed, draw, events.TeamB, testNow)
		if changed.ID <= first.ID {
			t.Fatalf("change ID %d, want above the first result %d", changed.ID, first.ID)
		}
		page, err := svc.Page(t.Context(), userAnna, roomLive, match)
		if err != nil || page.Result == nil || page.Result.ID != changed.ID || page.Result.WinningTeam != events.TeamB {
			t.Fatalf("Page result after the change = %+v, %v; want %+v", page.Result, err, changed)
		}

		cleared, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, nil))
		if err != nil || cleared != nil {
			t.Fatalf("clear = %+v, %v; want no result", cleared, err)
		}
		page, err = svc.Page(t.Context(), userAnna, roomLive, match)
		if err != nil || page.Result != nil || page.LatestDraw == nil || page.LatestDraw.ID != draw {
			t.Fatalf("Page after the clear = result %+v, draw %+v, %v; want no result and the draw kept", page.Result, page.LatestDraw, err)
		}
		rows := store.resultsOf(match)
		if len(rows) != 3 || rows[0].team != events.TeamA || rows[1].team != events.TeamB || rows[2].team != "" || rows[2].drawID != draw {
			t.Fatalf("stored rows = %+v, want A, B and a clear of draw %d, all kept", rows, draw)
		}
		requireActions(t, log, events.ActionDeclareResult, events.ActionDeclareResult, events.ActionClearResult)
		if e := log.entries[2]; e.ResultID != rows[2].id || e.DrawID != draw || e.EventID != match || e.UserID != userCreator {
			t.Fatalf("clear log entry = %+v, want the clear row %d of draw %d", e, rows[2].id, draw)
		}
	})

	t.Run("a declaration after a clear stores a new row", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		store.seedResult(match, draw, events.TeamA)
		store.seedResult(match, draw, "")
		svc, log := newService(store, testNow)

		got, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A")))
		if err != nil {
			t.Fatalf("SetResult: %v", err)
		}
		requireResult(t, got, draw, events.TeamA, testNow)
		if n := len(store.resultsOf(match)); n != 3 {
			t.Fatalf("stored rows = %d, want 3", n)
		}
		requireActions(t, log, events.ActionDeclareResult)
	})
}

// TestSetResultThatChangesNothing covers REQ-M032 and AC-M021: the same team and draw again, or a
// clear with no current result, answers the current result, stores no row and writes no line.
func TestSetResultThatChangesNothing(t *testing.T) {
	t.Parallel()

	t.Run("the same team and draw again answers the current result unchanged", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		id := store.seedResult(match, draw, events.TeamA)
		svc, log := newService(store, testNow.Add(time.Hour))

		got, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A")))
		if err != nil {
			t.Fatalf("SetResult: %v", err)
		}
		requireResult(t, got, draw, events.TeamA, testNow)
		if got.ID != id {
			t.Fatalf("result ID = %d, want the current result %d", got.ID, id)
		}
		if n := len(store.resultsOf(match)); n != 1 {
			t.Fatalf("stored rows = %d, want the one row only", n)
		}
		requireActions(t, log)
	})

	clears := []struct {
		name  string
		setup func(store *fakeStore, match, draw int64)
	}{
		{"a clear of a match with no result row", func(*fakeStore, int64, int64) {}},
		{"a clear of a match whose latest row is a clear", func(s *fakeStore, m, d int64) {
			s.seedResult(m, d, events.TeamB)
			s.seedResult(m, d, "")
		}},
	}
	for _, tt := range clears {
		t.Run(tt.name+" answers no result, and stores no row", func(t *testing.T) {
			t.Parallel()
			store, match, draw := finishedMatch()
			tt.setup(store, match, draw)
			before := len(store.resultsOf(match))
			svc, log := newService(store, testNow)

			got, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, nil))
			if err != nil || got != nil {
				t.Fatalf("clear = %+v, %v; want no result", got, err)
			}
			if n := len(store.resultsOf(match)); n != before {
				t.Fatalf("stored rows = %d, want %d", n, before)
			}
			requireActions(t, log)
		})
	}
}

func TestSetResultRefusals(t *testing.T) {
	t.Parallel()

	// target is the event and the input of a case, set up on the store of finishedMatch.
	type target struct {
		eventID int64
		in      events.ResultInput
	}
	notFinished := func(s *fakeStore, draw bool) target {
		m := s.seedMatch("Later", futureTime, 4, 2, userCreator)
		s.seedJoin(m, userAnna, testNow)
		if !draw {
			return target{m, resultOf(0, strPtr("A"))}
		}
		return target{m, resultOf(s.seedDraw(m, testNow, []int64{userCreator}, []int64{userAnna}), strPtr("A"))}
	}
	plain := func(s *fakeStore, team string) target {
		p := s.seedEvent("Plain", pastTime, 5, userCreator)
		return target{p, resultOf(1, strPtr(team))}
	}
	tests := []struct {
		name string
		// setup changes the store of finishedMatch and returns the target; nil keeps the match with
		// its draw and team A.
		setup    func(store *fakeStore, match, draw int64) target
		caller   int64
		room     int64
		want     error
		readBody bool
	}{
		{name: "a non-member gets not_found (AC-M003)", caller: userOutsider, want: events.ErrNotFound},
		{name: "the creator who left the room gets not_found (AC-M003, REQ-E031)", caller: userCreator, want: events.ErrNotFound,
			setup: func(s *fakeStore, m, d int64) target {
				s.setMember(userCreator, false)
				return target{m, resultOf(d, strPtr("A"))}
			}},
		{name: "a deleted event is not_found (REQ-M012)", caller: userCreator, want: events.ErrNotFound,
			setup: func(s *fakeStore, m, d int64) target {
				s.data.events[0].deleted = true
				return target{m, resultOf(d, strPtr("A"))}
			}},
		{name: "a missing event is not_found", caller: userCreator, want: events.ErrNotFound,
			setup: func(_ *fakeStore, _, d int64) target { return target{99, resultOf(d, strPtr("A"))} }},
		{name: "the event asked in another room is not_found", caller: userCreator, room: 77, want: events.ErrNotFound},
		{name: "a member who is not the creator gets not_creator (AC-M003, REQ-M010)", caller: userAnna, want: events.ErrNotCreator},
		{name: "a member who is not the creator of an event with no type gets not_creator, even with team C (AC-M005)", caller: userAnna,
			want: events.ErrNotCreator, setup: func(s *fakeStore, _, _ int64) target { return plain(s, "C") }},
		{name: "the creator of an event with no type gets not_football_match, before the input (AC-M002, AC-M005)", caller: userCreator,
			want: events.ErrResultNotFootballMatch, setup: func(s *fakeStore, _, _ int64) target { return plain(s, "C") }},
		{name: "a valid result for an event with no type is not_football_match (AC-M002, REQ-M071)", caller: userCreator,
			want: events.ErrResultNotFootballMatch, setup: func(s *fakeStore, _, _ int64) target { return plain(s, "A") }},
		{name: "team C is validation_failed (AC-M005)", caller: userCreator, want: events.ErrValidation, readBody: true,
			setup: func(_ *fakeStore, m, d int64) target { return target{m, resultOf(d, strPtr("C"))} }},
		{name: "an empty team is validation_failed", caller: userCreator, want: events.ErrValidation, readBody: true,
			setup: func(_ *fakeStore, m, d int64) target { return target{m, resultOf(d, strPtr(""))} }},
		{name: "team a in lower case is validation_failed", caller: userCreator, want: events.ErrValidation, readBody: true,
			setup: func(_ *fakeStore, m, d int64) target { return target{m, resultOf(d, strPtr("a"))} }},
		{name: "team C on a match whose time has not passed is validation_failed, before event_not_finished (REQ-M072)", caller: userCreator,
			want: events.ErrValidation, readBody: true,
			setup: func(s *fakeStore, _, _ int64) target {
				tg := notFinished(s, true)
				tg.in.WinningTeam = strPtr("C")
				return tg
			}},
		{name: "a declaration before the time is event_not_finished (AC-M004)", caller: userCreator, want: events.ErrEventNotFinished, readBody: true,
			setup: func(s *fakeStore, _, _ int64) target { return notFinished(s, true) }},
		{name: "a clear before the time is event_not_finished (AC-M004)", caller: userCreator, want: events.ErrEventNotFinished, readBody: true,
			setup: func(s *fakeStore, _, _ int64) target {
				tg := notFinished(s, true)
				tg.in.WinningTeam = nil
				return tg
			}},
		{name: "a match with no draw whose time has not passed is event_not_finished, before no_draw (AC-M005)", caller: userCreator,
			want: events.ErrEventNotFinished, readBody: true, setup: func(s *fakeStore, _, _ int64) target { return notFinished(s, false) }},
		{name: "a match with no draw after the time is no_draw (AC-M006)", caller: userCreator, want: events.ErrNoDraw, readBody: true,
			setup: func(s *fakeStore, _, _ int64) target {
				m := s.seedMatch("Undrawn", pastTime, 4, 2, userCreator)
				return target{m, resultOf(1, strPtr("A"))}
			}},
		{name: "a clear of a match with no draw is no_draw", caller: userCreator, want: events.ErrNoDraw, readBody: true,
			setup: func(s *fakeStore, _, _ int64) target {
				m := s.seedMatch("Undrawn", pastTime, 4, 2, userCreator)
				return target{m, resultOf(1, nil)}
			}},
		{name: "a draw that is not the latest is draw_not_latest (AC-M006)", caller: userCreator, want: events.ErrDrawNotLatest, readBody: true,
			setup: func(s *fakeStore, m, d int64) target {
				s.seedDraw(m, testNow, []int64{userAnna}, []int64{userCreator})
				return target{m, resultOf(d, strPtr("A"))}
			}},
		{name: "draw ID 0 is draw_not_latest", caller: userCreator, want: events.ErrDrawNotLatest, readBody: true,
			setup: func(_ *fakeStore, m, _ int64) target { return target{m, resultOf(0, strPtr("A"))} }},
		{name: "a negative draw ID is draw_not_latest", caller: userCreator, want: events.ErrDrawNotLatest, readBody: true,
			setup: func(_ *fakeStore, m, _ int64) target { return target{m, resultOf(-1, strPtr("B"))} }},
		{name: "the latest draw of another event is draw_not_latest", caller: userCreator, want: events.ErrDrawNotLatest, readBody: true,
			setup: func(s *fakeStore, m, _ int64) target {
				other := s.seedMatch("Other", pastTime, 4, 2, userCreator)
				return target{m, resultOf(s.seedDraw(other, testNow, []int64{userCreator}, []int64{userBen}), strPtr("A"))}
			}},
		{name: "a clear that names an old draw is draw_not_latest, not a request that changes nothing (REQ-M072 (7))", caller: userCreator,
			want: events.ErrDrawNotLatest, readBody: true,
			setup: func(s *fakeStore, m, d int64) target {
				s.seedDraw(m, testNow, []int64{userAnna}, []int64{userCreator})
				return target{m, resultOf(d, nil)}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name+"; nothing is stored", func(t *testing.T) {
			t.Parallel()
			store, match, draw := finishedMatch()
			tg := target{match, resultOf(draw, strPtr("A"))}
			if tt.setup != nil {
				tg = tt.setup(store, match, draw)
			}
			room := roomLive
			if tt.room != 0 {
				room = tt.room
			}
			rowsBefore := len(store.data.results)
			svc, log := newService(store, testNow)
			read := false

			got, err := svc.SetResultFrom(t.Context(), tt.caller, room, tg.eventID, func() (events.ResultInput, error) {
				read = true
				return tg.in, nil
			})
			if !errors.Is(err, tt.want) || got != nil {
				t.Fatalf("SetResultFrom = %+v, %v; want %v", got, err, tt.want)
			}
			if read != tt.readBody {
				t.Fatalf("input read = %t, want %t (REQ-M072 order)", read, tt.readBody)
			}
			if n := len(store.data.results); n != rowsBefore {
				t.Fatalf("result rows = %d, want %d", n, rowsBefore)
			}
			requireActions(t, log)
		})
	}

	t.Run("a read error of the input is returned unchanged, and nothing is stored", func(t *testing.T) {
		t.Parallel()
		store, match, _ := finishedMatch()
		svc, log := newService(store, testNow)
		errBody := errors.New("test: body not readable")

		_, err := svc.SetResultFrom(t.Context(), userCreator, roomLive, match, func() (events.ResultInput, error) { return events.ResultInput{}, errBody })
		if !errors.Is(err, errBody) {
			t.Fatalf("SetResultFrom error = %v, want the read error", err)
		}
		requireNoResultRow(t, store, log, match)
	})

	for _, op := range []string{"InsertResult", "LatestResult"} {
		t.Run("a failure of "+op+" stores nothing and writes no line (REQ-E074)", func(t *testing.T) {
			t.Parallel()
			store, match, draw := finishedMatch()
			store.fault(op, errBoom)
			svc, log := newService(store, testNow)

			if _, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, strPtr("A"))); !errors.Is(err, errBoom) {
				t.Fatalf("SetResult error = %v, want the failure", err)
			}
			requireNoResultRow(t, store, log, match)
		})
	}
}

// TestSetResultReadsTheClockOnceAfterTheLock covers REQ-M012 and REQ-M074 (AC-M017, code part):
// the clock is read once, after the event row lock is taken and before the row is stored, and it
// is the time of the finished check and of declaredAt. A refusal before the input reads no clock.
func TestSetResultReadsTheClockOnceAfterTheLock(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		caller int64
		team   *string
		start  time.Time
		want   []string
	}{
		{"a declaration", userCreator, strPtr("A"), pastTime, []string{"LockEvent", "now", "InsertResult"}},
		{"a clear that changes nothing", userCreator, nil, pastTime, []string{"LockEvent", "now"}},
		{"a refusal as event_not_finished", userCreator, strPtr("A"), futureTime, []string{"LockEvent", "now"}},
		{"a refusal as not_creator", userAnna, strPtr("A"), pastTime, []string{"LockEvent"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store, match, draw := finishedMatch()
			store.data.events[0].startsAt = tt.start
			clock := func() time.Time {
				store.ops = append(store.ops, "now")
				return testNow
			}
			svc := events.NewService(store, clock, nil)

			_, _ = svc.SetResult(t.Context(), tt.caller, roomLive, match, resultOf(draw, tt.team))
			if !slices.Equal(store.ops, tt.want) {
				t.Fatalf("calls = %v, want %v", store.ops, tt.want)
			}
		})
	}
}
