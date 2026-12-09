package events_test

import (
	"errors"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// decidedMatch returns the store of finishedMatch with Ben as a third participant, a maximum of 6,
// and a current result: team A of the draw. It returns the match, the draw and the result.
func decidedMatch() (store *fakeStore, match, draw, result int64) {
	store, match, draw = finishedMatch()
	store.data.events[0].maximum = 6
	store.seedJoin(match, userBen, testNow.Add(-2*time.Hour))
	result = store.seedResult(match, draw, events.TeamA)
	return store, match, draw, result
}

// TestDrawWhileAResultExists covers REQ-M022 and REQ-M073 (AC-M007): EV9 refuses a draw while the
// football match has a current result, after the input check and before the participant check.
func TestDrawWhileAResultExists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caller int64
		in     events.DrawInput
		want   error
	}{
		{"a valid selection is result_declared (AC-M007)", userCreator, drawOf(userCreator, userAnna), events.ErrResultBlocksDraw},
		{"a selection of 1 is validation_failed, before result_declared (REQ-M073)", userCreator, drawOf(userCreator), events.ErrValidation},
		{"a selected non-participant is result_declared, before selected_not_participant (REQ-M073)", userCreator,
			drawOf(userCreator, userOutsider), events.ErrResultBlocksDraw},
		{"a member who is not the creator gets not_creator", userAnna, drawOf(userCreator, userAnna), events.ErrNotCreator},
	}
	for _, tt := range tests {
		t.Run(tt.name+"; nothing is stored", func(t *testing.T) {
			t.Parallel()
			store, match, _, _ := decidedMatch()
			svc, log := newService(store, testNow)

			_, err := svc.Draw(t.Context(), tt.caller, roomLive, match, tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Draw error = %v, want %v", err, tt.want)
			}
			if n := len(store.drawsOf(match)); n != 1 {
				t.Fatalf("draws = %d, want the one draw only", n)
			}
			requireActions(t, log)
		})
	}

	t.Run("the refusal is result_declared for every caller that checks the code", func(t *testing.T) {
		t.Parallel()
		store, match, _, _ := decidedMatch()
		svc, _ := newService(store, testNow)

		_, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna))
		if !errors.Is(err, events.ErrResultDeclared) || errors.Is(err, events.ErrResultBlocksTimeChange) {
			t.Fatalf("Draw error = %v, want result_declared for a draw", err)
		}
	})

	t.Run("after a clear, a draw is stored again (AC-M007, REQ-M031)", func(t *testing.T) {
		t.Parallel()
		store, match, draw, _ := decidedMatch()
		svc, log := newService(store, testNow)

		if _, err := svc.SetResult(t.Context(), userCreator, roomLive, match, resultOf(draw, nil)); err != nil {
			t.Fatalf("clear: %v", err)
		}
		d, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna))
		if err != nil || d.ID <= draw {
			t.Fatalf("Draw after the clear = %d, %v; want a new draw", d.ID, err)
		}
		requireActions(t, log, events.ActionClearResult, events.ActionDrawTeams)
	})

	t.Run("a failed read of the result fails the draw, and nothing is stored", func(t *testing.T) {
		t.Parallel()
		store, match, _, _ := decidedMatch()
		store.fault("LatestResult", errBoom)
		svc, log := newService(store, testNow)

		if _, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna)); !errors.Is(err, errBoom) {
			t.Fatalf("Draw error = %v, want the failure", err)
		}
		if n := len(store.drawsOf(match)); n != 1 {
			t.Fatalf("draws = %d, want the one draw only", n)
		}
		requireActions(t, log)
	})
}

// TestEditWhileAResultExists covers REQ-M023 and REQ-M073 (AC-M008): EV4 refuses a new time of a
// football match with a current result, after the input checks and before the seat check. A save
// that keeps the stored time, compared as an instant, is not a new time.
func TestEditWhileAResultExists(t *testing.T) {
	t.Parallel()
	// The stored time of the match is pastTime, 09:59 UTC.
	const stored = "2026-12-03T09:59:00Z"

	accepted := []struct {
		name string
		in   events.EditInput
	}{
		{"a new name (AC-M008)", events.EditInput{Name: strPtr("Renamed")}},
		{"the stored time with a new name, as the edit dialog sends it (AC-M008)", events.EditInput{Name: strPtr("Renamed"), StartsAt: strPtr(stored)}},
		{"the stored time in another offset, the same instant", events.EditInput{StartsAt: strPtr("2026-12-03T10:59:00+01:00")}},
		{"a new team size allowed by REQ-T016 to REQ-T018 (AC-M008)", events.EditInput{TeamSize: sentTeamSize(4)}},
		{"a new maximum", events.EditInput{MaximumUsers: intPtr(5)}},
	}
	for _, tt := range accepted {
		t.Run(tt.name+" is saved, and the result is unchanged", func(t *testing.T) {
			t.Parallel()
			store, match, draw, result := decidedMatch()
			svc, log := newService(store, testNow)

			if _, err := svc.Edit(t.Context(), userCreator, roomLive, match, tt.in); err != nil {
				t.Fatalf("Edit: unexpected error: %v", err)
			}
			page, err := svc.Page(t.Context(), userAnna, roomLive, match)
			if err != nil || page.Result == nil || page.Result.ID != result || page.Result.DrawID != draw {
				t.Fatalf("Page result after the edit = %+v, %v; want result %d unchanged", page.Result, err, result)
			}
			if e, _ := store.event(match); !e.startsAt.Equal(pastTime) {
				t.Fatalf("stored time = %v, want %v", e.startsAt, pastTime)
			}
			requireActions(t, log, events.ActionEdit)
		})
	}

	refused := []struct {
		name string
		in   events.EditInput
		want error
	}{
		{"a new time in the future is result_declared (AC-M008)", events.EditInput{StartsAt: strPtr("2026-12-03T12:00:00Z")}, events.ErrResultBlocksTimeChange},
		{"a new time with a new name is result_declared, and the name is not saved", events.EditInput{Name: strPtr("Renamed"), StartsAt: strPtr("2026-12-03T12:00:00Z")},
			events.ErrResultBlocksTimeChange},
		{"a new time in the past is validation_failed, before result_declared (AC-M008)", events.EditInput{StartsAt: strPtr("2026-12-03T09:00:00Z")}, events.ErrValidation},
		{"a new time with a maximum below the seats is result_declared, before max_below_participants (REQ-M073)",
			events.EditInput{StartsAt: strPtr("2026-12-03T12:00:00Z"), MaximumUsers: intPtr(2)}, events.ErrResultBlocksTimeChange},
		{"a maximum below the seats with the stored time is max_below_participants", events.EditInput{StartsAt: strPtr(stored), MaximumUsers: intPtr(2)},
			events.ErrMaxBelowParticipants},
	}
	for _, tt := range refused {
		t.Run(tt.name+"; nothing changes", func(t *testing.T) {
			t.Parallel()
			store, match, _, _ := decidedMatch()
			svc, log := newService(store, testNow)

			_, err := svc.Edit(t.Context(), userCreator, roomLive, match, tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Edit error = %v, want %v", err, tt.want)
			}
			if e, _ := store.event(match); e.name != "Match" || !e.startsAt.Equal(pastTime) || e.maximum != 6 {
				t.Fatalf("stored event = %+v, want it unchanged", e)
			}
			requireActions(t, log)
		})
	}

	t.Run("the refusal is result_declared for a time change", func(t *testing.T) {
		t.Parallel()
		store, match, _, _ := decidedMatch()
		svc, _ := newService(store, testNow)

		_, err := svc.Edit(t.Context(), userCreator, roomLive, match, events.EditInput{StartsAt: strPtr("2026-12-03T12:00:00Z")})
		if !errors.Is(err, events.ErrResultDeclared) || errors.Is(err, events.ErrResultBlocksDraw) {
			t.Fatalf("Edit error = %v, want result_declared for a time change", err)
		}
	})

	allowed := []struct {
		name  string
		setup func(store *fakeStore, match, draw int64)
	}{
		{"a football match whose result was cleared", func(s *fakeStore, m, d int64) { s.seedResult(m, d, "") }},
		{"a football match with a draw and no result", func(s *fakeStore, _, _ int64) { s.data.results = nil }},
	}
	for _, tt := range allowed {
		t.Run("a new time of "+tt.name+" is saved (REQ-M031)", func(t *testing.T) {
			t.Parallel()
			store, match, draw, _ := decidedMatch()
			tt.setup(store, match, draw)
			svc, _ := newService(store, testNow)

			got, err := svc.Edit(t.Context(), userCreator, roomLive, match, events.EditInput{StartsAt: strPtr("2026-12-03T12:00:00Z")})
			if err != nil || !got.StartsAt.Equal(testNow.Add(2*time.Hour)) {
				t.Fatalf("Edit = %v, %v; want the new time", got.StartsAt, err)
			}
		})
	}

	t.Run("an event with no type changes its time without reading a result (REQ-M002)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		store.fault("LatestResult", errBoom)
		svc, _ := newService(store, testNow)

		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, events.EditInput{StartsAt: strPtr("2026-12-03T12:00:00Z")}); err != nil {
			t.Fatalf("Edit of an event with no type: %v", err)
		}
	})

	t.Run("a football match that keeps its time does not read a result", func(t *testing.T) {
		t.Parallel()
		store, match, _, _ := decidedMatch()
		store.fault("LatestResult", errBoom)
		svc, _ := newService(store, testNow)

		if _, err := svc.Edit(t.Context(), userCreator, roomLive, match, events.EditInput{Name: strPtr("Renamed"), StartsAt: strPtr(stored)}); err != nil {
			t.Fatalf("Edit that keeps the time: %v", err)
		}
	})

	t.Run("a failed read of the result fails a time change, and nothing changes", func(t *testing.T) {
		t.Parallel()
		store, match, _, _ := decidedMatch()
		store.fault("LatestResult", errBoom)
		svc, log := newService(store, testNow)

		if _, err := svc.Edit(t.Context(), userCreator, roomLive, match, events.EditInput{StartsAt: strPtr("2026-12-03T12:00:00Z")}); !errors.Is(err, errBoom) {
			t.Fatalf("Edit error = %v, want the failure", err)
		}
		if e, _ := store.event(match); !e.startsAt.Equal(pastTime) {
			t.Fatalf("stored time = %v, want it unchanged", e.startsAt)
		}
		requireActions(t, log)
	})
}

// TestPageResult covers REQ-M050 and REQ-M070: EV3 carries the current result of a football match
// to every member who can see it, and no result for an event with no type, a match with no result,
// or a cleared one. A result always names the latest draw of the page.
func TestPageResult(t *testing.T) {
	t.Parallel()

	t.Run("an event with no type and a football match with no result have no result (REQ-M070)", func(t *testing.T) {
		t.Parallel()
		store, match, draw := finishedMatch()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)

		for _, id := range []int64{party, match} {
			page, err := svc.Page(t.Context(), userAnna, roomLive, id)
			if err != nil || page.Result != nil {
				t.Fatalf("Page of event %d result = %+v, %v; want none", id, page.Result, err)
			}
		}
		page, _ := svc.Page(t.Context(), userAnna, roomLive, match)
		if page.LatestDraw == nil || page.LatestDraw.ID != draw {
			t.Fatalf("Page latest draw = %+v, want draw %d", page.LatestDraw, draw)
		}
	})

	t.Run("the current result is the row with the highest ID, shown to every member with its draw (AC-M001, REQ-M030)", func(t *testing.T) {
		t.Parallel()
		store, match, draw, _ := decidedMatch()
		latest := store.seedResult(match, draw, events.TeamB)
		svc, _ := newService(store, testNow)

		for _, viewer := range []int64{userCreator, userAnna, userDan} {
			page, err := svc.Page(t.Context(), viewer, roomLive, match)
			if err != nil {
				t.Fatalf("Page of %d: %v", viewer, err)
			}
			requireResult(t, page.Result, draw, events.TeamB, testNow)
			if page.Result.ID != latest || page.LatestDraw == nil || page.LatestDraw.ID != page.Result.DrawID {
				t.Fatalf("Page of %d = result %+v, draw %+v; want result %d naming the latest draw", viewer, page.Result, page.LatestDraw, latest)
			}
		}
	})

	t.Run("a cleared result is no result, and the draw stays (REQ-M031)", func(t *testing.T) {
		t.Parallel()
		store, match, draw, _ := decidedMatch()
		store.seedResult(match, draw, "")
		svc, _ := newService(store, testNow)

		page, err := svc.Page(t.Context(), userAnna, roomLive, match)
		if err != nil || page.Result != nil || page.LatestDraw == nil || page.LatestDraw.ID != draw {
			t.Fatalf("Page = result %+v, draw %+v, %v; want no result and draw %d", page.Result, page.LatestDraw, err, draw)
		}
	})

	t.Run("a non-member gets not_found (REQ-M050)", func(t *testing.T) {
		t.Parallel()
		store, match, _, _ := decidedMatch()
		svc, _ := newService(store, testNow)

		if _, err := svc.Page(t.Context(), userOutsider, roomLive, match); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Page by a non-member error = %v, want ErrNotFound", err)
		}
	})

	for _, op := range []string{"LatestResult", "Draw"} {
		t.Run("a failed "+op+" read fails the page of a match with a result", func(t *testing.T) {
			t.Parallel()
			store, match, _, _ := decidedMatch()
			store.fault(op, errBoom)
			svc, _ := newService(store, testNow)

			if _, err := svc.Page(t.Context(), userAnna, roomLive, match); !errors.Is(err, errBoom) {
				t.Fatalf("Page error = %v, want the read failure", err)
			}
		})
	}
}
