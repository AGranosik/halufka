package events_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// drawOf returns the draw input that selects ids.
func drawOf(ids ...int64) events.DrawInput {
	return events.DrawInput{UserIDs: ids}
}

// memberIDs returns the user IDs of a drawn team, in its order.
func memberIDs(team []events.DrawMember) []int64 {
	out := []int64{}
	for _, m := range team {
		out = append(out, m.UserID)
	}
	return out
}

// requireNoDraw fails the test when eventID has a stored draw or the log has a line.
func requireNoDraw(t *testing.T, store *fakeStore, log *recordingLog, eventID int64) {
	t.Helper()
	if d := store.drawsOf(eventID); len(d) != 0 {
		t.Fatalf("draws after a refused draw = %+v, want none", d)
	}
	if len(store.data.drawMembers) != 0 {
		t.Fatalf("member rows after a refused draw = %+v, want none", store.data.drawMembers)
	}
	requireActions(t, log)
}

// matchOfFive returns a store with a football match of maximum 6 and team size 4, whose
// participants are the creator, Anna, Ben, Cara and Dan.
func matchOfFive() (*fakeStore, int64) {
	store := newFakeStore()
	match := store.seedMatch("Match", futureTime, 6, 4, userCreator)
	for _, u := range []int64{userAnna, userBen, userCara, userDan} {
		store.seedJoin(match, u, testNow)
	}
	return store, match
}

func TestDraw(t *testing.T) {
	t.Parallel()

	t.Run("the creator draws 4 of 5 participants: two teams of 2, stored with the drawer and the time, and one draw_teams line (AC-T006, AC-T016, AC-T030)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		svc, log := newService(store, testNow)
		selected := []int64{userCreator, userAnna, userBen, userCara}

		got, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(selected...))
		if err != nil {
			t.Fatalf("Draw: unexpected error: %v", err)
		}
		requireSplit(t, selected, memberIDs(got.TeamA), memberIDs(got.TeamB))
		if slices.Contains(slices.Concat(memberIDs(got.TeamA), memberIDs(got.TeamB)), userDan) {
			t.Fatal("Dan, who was not selected, is in a team")
		}
		for _, m := range slices.Concat(got.TeamA, got.TeamB) {
			if !m.InEvent || m.Login == "" || m.Name == "" || m.Surname == "" {
				t.Fatalf("member %+v, want login, name and surname, and inEvent true", m)
			}
		}
		draws := store.drawsOf(match)
		if len(draws) != 1 || draws[0].id != got.ID || draws[0].drawnBy != userCreator || !draws[0].drawnAt.Equal(testNow) {
			t.Fatalf("stored draws = %+v, want draw %d by the creator at %v", draws, got.ID, testNow)
		}
		if !got.DrawnAt.Equal(testNow) {
			t.Fatalf("DrawnAt = %v, want %v", got.DrawnAt, testNow)
		}
		if a, b := store.membersOf(got.ID, "A"), store.membersOf(got.ID, "B"); len(a) != 2 || len(b) != 2 {
			t.Fatalf("stored member rows A %v, B %v; want 2 each", a, b)
		}
		requireActions(t, log, events.ActionDrawTeams)
		entry := log.entries[0]
		if entry.UserID != userCreator || entry.RoomID != roomLive || entry.EventID != match || entry.DrawID != got.ID || !entry.At.Equal(testNow) {
			t.Fatalf("log entry = %+v, want the user, the room, the event, the draw and the time", entry)
		}
	})

	t.Run("the scripted random source decides the teams (REQ-T026)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		svc, _ := newService(store, testNow)
		// Fisher-Yates on [creator, Anna, Ben, Cara] with no swap keeps the order: the first
		// half is team A.
		svc.SetIntn(func(n int) (int, error) { return n - 1, nil })

		got, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna, userBen, userCara))
		if err != nil {
			t.Fatalf("Draw: unexpected error: %v", err)
		}
		a, b := memberIDs(got.TeamA), memberIDs(got.TeamB)
		slices.Sort(a)
		slices.Sort(b)
		if !slices.Equal(a, []int64{userCreator, userAnna}) || !slices.Equal(b, []int64{userBen, userCara}) {
			t.Fatalf("teams = %v and %v, want [creator Anna] and [Ben Cara]", a, b)
		}
	})

	t.Run("a draw after the event time is allowed (AC-T010, REQ-T023)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		match := store.seedMatch("Match", pastTime, 4, 2, userCreator)
		store.seedJoin(match, userAnna, testNow.Add(-time.Hour))
		svc, _ := newService(store, testNow)

		if _, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna)); err != nil {
			t.Fatalf("Draw after the time: unexpected error: %v", err)
		}
	})

	t.Run("a second draw is stored with a higher ID, the first is kept, and the page shows the second (AC-T012, REQ-T029)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		svc, log := newService(store, testNow)
		sel := drawOf(userCreator, userAnna, userBen, userCara)

		first, err := svc.Draw(t.Context(), userCreator, roomLive, match, sel)
		if err != nil {
			t.Fatalf("first Draw: %v", err)
		}
		second, err := svc.Draw(t.Context(), userCreator, roomLive, match, sel)
		if err != nil {
			t.Fatalf("second Draw: %v", err)
		}
		if second.ID <= first.ID {
			t.Fatalf("second draw ID %d, want above the first %d", second.ID, first.ID)
		}
		if n := len(store.drawsOf(match)); n != 2 {
			t.Fatalf("stored draws = %d, want both kept", n)
		}
		page, err := svc.Page(t.Context(), userBen, roomLive, match)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != second.ID {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, second.ID)
		}
		requireActions(t, log, events.ActionDrawTeams, events.ActionDrawTeams)
	})

	t.Run("the clock is read after the event lock and before the draw is stored (REQ-T029, REQ-T056)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		clock := func() time.Time {
			store.ops = append(store.ops, "now")
			return testNow
		}
		svc := events.NewService(store, clock, nil)

		if _, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna, userBen, userCara)); err != nil {
			t.Fatalf("Draw: %v", err)
		}
		if want := []string{"LockEvent", "now", "InsertDraw"}; !slices.Equal(store.ops, want) {
			t.Fatalf("calls = %v, want %v", store.ops, want)
		}
	})

	t.Run("the team size changed before the draw is the one used (AC-T020, AC-T033, REQ-T019, REQ-T022)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		svc, _ := newService(store, testNow)
		sel4 := drawOf(userCreator, userAnna, userBen, userCara)

		d1, err := svc.Draw(t.Context(), userCreator, roomLive, match, sel4)
		if err != nil {
			t.Fatalf("Draw of 4: %v", err)
		}
		if _, err := svc.Edit(t.Context(), userCreator, roomLive, match, events.EditInput{TeamSize: sentTeamSize(2)}); err != nil {
			t.Fatalf("Edit to team size 2: %v", err)
		}
		page, err := svc.Page(t.Context(), userCreator, roomLive, match)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != d1.ID || len(page.LatestDraw.TeamA)+len(page.LatestDraw.TeamB) != 4 {
			t.Fatalf("Page after the change = %+v, %v; want draw %d of 4 unchanged", page.LatestDraw, err, d1.ID)
		}
		if _, err := svc.Draw(t.Context(), userCreator, roomLive, match, sel4); !errors.Is(err, events.ErrValidation) {
			t.Fatalf("Draw of 4 with team size 2 error = %v, want ErrValidation", err)
		}
		if _, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userAnna, userDan)); err != nil {
			t.Fatalf("Draw of 2 with team size 2: %v", err)
		}
	})
}

func TestDrawRefusals(t *testing.T) {
	t.Parallel()
	valid := drawOf(userCreator, userAnna, userBen, userCara)

	tests := []struct {
		name string
		// setup changes the store of matchOfFive, and returns the event to draw on.
		setup    func(store *fakeStore, match int64) int64
		caller   int64
		in       events.DrawInput
		want     error
		readBody bool
	}{
		{name: "a non-member gets not_found (AC-T007, REQ-T020)", caller: userOutsider, in: valid, want: events.ErrNotFound},
		{name: "the creator who left the room gets not_found (AC-T007, REQ-E031)", caller: userCreator, in: valid, want: events.ErrNotFound,
			setup: func(s *fakeStore, m int64) int64 { s.setMember(userCreator, false); return m }},
		{name: "a draw on a deleted event is not_found (AC-T021, REQ-T031)", caller: userCreator, in: valid, want: events.ErrNotFound,
			setup: func(s *fakeStore, m int64) int64 { s.data.events[0].deleted = true; return m }},
		{name: "a draw on a missing event is not_found", caller: userCreator, in: valid, want: events.ErrNotFound,
			setup: func(*fakeStore, int64) int64 { return 99 }},
		{name: "a member who is not the creator gets not_creator (AC-T007, REQ-T020)", caller: userAnna, in: valid, want: events.ErrNotCreator},
		{name: "a member who is not the creator gets not_creator on an event with no type, with 1 user ID (AC-T024, REQ-T055)", caller: userAnna,
			in: drawOf(userAnna), want: events.ErrNotCreator,
			setup: func(s *fakeStore, _ int64) int64 { return s.seedEvent("Plain", futureTime, 5, userCreator) }},
		{name: "a draw on an event with no type is not_football_match, before the input (AC-T009, AC-T024, REQ-T054)", caller: userCreator,
			in: drawOf(userCreator), want: events.ErrNotFootballMatch,
			setup: func(s *fakeStore, _ int64) int64 { return s.seedEvent("Plain", futureTime, 5, userCreator) }},
		{name: "no user ID is validation_failed (REQ-T022)", caller: userCreator, in: drawOf(), want: events.ErrValidation, readBody: true},
		{name: "1 user ID is validation_failed (AC-T008)", caller: userCreator, in: drawOf(userCreator), want: events.ErrValidation, readBody: true},
		{name: "the same user twice is validation_failed (AC-T008)", caller: userCreator, in: drawOf(userCreator, userAnna, userAnna, userBen),
			want: events.ErrValidation, readBody: true},
		{name: "3 users, an odd number, are validation_failed (AC-T008)", caller: userCreator, in: drawOf(userCreator, userAnna, userBen),
			want: events.ErrValidation, readBody: true},
		{name: "2 users with team size 4 are validation_failed (AC-T008, REQ-T022)", caller: userCreator, in: drawOf(userCreator, userAnna),
			want: events.ErrValidation, readBody: true},
		{name: "6 users with team size 4 are validation_failed (AC-T008, REQ-T022)", caller: userCreator,
			in: drawOf(userCreator, userAnna, userBen, userCara, userDan, userOutsider), want: events.ErrValidation, readBody: true},
		{name: "a non-participant with too few users is validation_failed, before the participant check (AC-T024, REQ-T055)", caller: userCreator,
			in: drawOf(userOutsider), want: events.ErrValidation, readBody: true},
		{name: "a selection of 3 with 3 participants and team size 4 is validation_failed (AC-T034)", caller: userCreator,
			in: drawOf(userCreator, userAnna, userBen), want: events.ErrValidation, readBody: true,
			setup: func(s *fakeStore, _ int64) int64 {
				m := s.seedMatch("Small", futureTime, 6, 4, userCreator)
				s.seedJoin(m, userAnna, testNow)
				s.seedJoin(m, userBen, testNow)
				return m
			}},
		{name: "a user who is not a participant is selected_not_participant (AC-T008, AC-T024, REQ-T021)", caller: userCreator,
			in: drawOf(userCreator, userAnna, userBen, userOutsider), want: events.ErrSelectedNotParticipant, readBody: true},
		{name: "a user who left the event is selected_not_participant (REQ-T021)", caller: userCreator, in: valid,
			want: events.ErrSelectedNotParticipant, readBody: true,
			setup: func(s *fakeStore, m int64) int64 {
				s.data.parts[2].ended, s.data.parts[2].reason = true, events.EndLeft
				return m
			}},
		{name: "a user who left the room is selected_not_participant (REQ-T021, REQ-E081)", caller: userCreator, in: valid,
			want: events.ErrSelectedNotParticipant, readBody: true,
			setup: func(s *fakeStore, m int64) int64 { s.setMember(userBen, false); return m }},
		{name: "a soft-deleted account is selected_not_participant (REQ-T021, REQ-E032)", caller: userCreator, in: valid,
			want: events.ErrSelectedNotParticipant, readBody: true,
			setup: func(s *fakeStore, m int64) int64 { s.softDeleteUser(userCara); return m }},
	}
	for _, tt := range tests {
		t.Run(tt.name+"; nothing is stored", func(t *testing.T) {
			t.Parallel()
			store, match := matchOfFive()
			target := match
			if tt.setup != nil {
				target = tt.setup(store, match)
			}
			svc, log := newService(store, testNow)
			read := false

			_, err := svc.DrawFrom(t.Context(), tt.caller, roomLive, target, func() (events.DrawInput, error) {
				read = true
				return tt.in, nil
			})
			if !errors.Is(err, tt.want) {
				t.Fatalf("DrawFrom error = %v, want %v", err, tt.want)
			}
			if read != tt.readBody {
				t.Fatalf("input read = %t, want %t (REQ-T055 order)", read, tt.readBody)
			}
			requireNoDraw(t, store, log, target)
		})
	}

	t.Run("a read error of the input is returned unchanged, and nothing is stored", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		svc, log := newService(store, testNow)
		errBody := errors.New("test: body not readable")

		_, err := svc.DrawFrom(t.Context(), userCreator, roomLive, match, func() (events.DrawInput, error) { return events.DrawInput{}, errBody })
		if !errors.Is(err, errBody) {
			t.Fatalf("DrawFrom error = %v, want the read error", err)
		}
		requireNoDraw(t, store, log, match)
	})

	failures := []struct {
		name  string
		setup func(store *fakeStore, svc *events.Service)
	}{
		{"a failure of the random source", func(_ *fakeStore, svc *events.Service) {
			svc.SetIntn(func(int) (int, error) { return 0, errBoom })
		}},
		{"a failed draw write", func(store *fakeStore, _ *events.Service) { store.fault("InsertDraw", errBoom) }},
		{"a failed read back", func(store *fakeStore, _ *events.Service) { store.fault("Draw", errBoom) }},
	}
	for _, tt := range failures {
		t.Run(tt.name+" stores nothing and writes no line (REQ-E074)", func(t *testing.T) {
			t.Parallel()
			store, match := matchOfFive()
			svc, log := newService(store, testNow)
			tt.setup(store, svc)

			if _, err := svc.Draw(t.Context(), userCreator, roomLive, match, valid); !errors.Is(err, errBoom) {
				t.Fatalf("Draw error = %v, want the failure", err)
			}
			requireNoDraw(t, store, log, match)
		})
	}
}

func TestPageLatestDraw(t *testing.T) {
	t.Parallel()

	t.Run("an event with no type and a football match with no draw have no latest draw (AC-T026, REQ-T052)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		match := store.seedMatch("Match", futureTime, 4, 2, userCreator)
		svc, _ := newService(store, testNow)

		for _, id := range []int64{party, match} {
			page, err := svc.Page(t.Context(), userAnna, roomLive, id)
			if err != nil || page.LatestDraw != nil {
				t.Fatalf("Page of event %d latest draw = %+v, %v; want none", id, page.LatestDraw, err)
			}
		}
	})

	t.Run("the latest draw is the one with the highest ID, whatever its draw time (AC-T012, REQ-T029)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		match := store.seedMatch("Match", futureTime, 4, 2, userCreator)
		store.seedJoin(match, userAnna, testNow)
		store.seedDraw(match, testNow.Add(time.Hour), []int64{userCreator}, []int64{userAnna})
		d2 := store.seedDraw(match, testNow.Add(-time.Hour), []int64{userAnna}, []int64{userCreator})
		svc, _ := newService(store, testNow)

		page, err := svc.Page(t.Context(), userBen, roomLive, match)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != d2 {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, d2)
		}
		if a := memberIDs(page.LatestDraw.TeamA); !slices.Equal(a, []int64{userAnna}) {
			t.Fatalf("team A = %v, want [Anna]", a)
		}
	})

	t.Run("after the draw, a leaver is shown with inEvent false, a soft-deleted account is not shown, and a joiner is in no team (AC-T013, REQ-T030)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		svc, _ := newService(store, testNow)
		svc.SetIntn(func(n int) (int, error) { return n - 1, nil })
		d, err := svc.Draw(t.Context(), userCreator, roomLive, match, drawOf(userCreator, userAnna, userBen, userCara))
		if err != nil {
			t.Fatalf("Draw: %v", err)
		}
		if err := svc.Leave(t.Context(), userAnna, roomLive, match); err != nil {
			t.Fatalf("Leave of Anna: %v", err)
		}
		store.softDeleteUser(userCara)

		page, err := svc.Page(t.Context(), userDan, roomLive, match)
		if err != nil || page.LatestDraw == nil || page.LatestDraw.ID != d.ID {
			t.Fatalf("Page latest draw = %+v, %v; want draw %d", page.LatestDraw, err, d.ID)
		}
		got := map[int64]bool{}
		for _, m := range slices.Concat(page.LatestDraw.TeamA, page.LatestDraw.TeamB) {
			got[m.UserID] = m.InEvent
		}
		want := map[int64]bool{userCreator: true, userAnna: false, userBen: true}
		if len(got) != len(want) {
			t.Fatalf("shown members = %v, want %v (Cara's account is soft-deleted)", got, want)
		}
		for u, in := range want {
			if v, ok := got[u]; !ok || v != in {
				t.Fatalf("shown members = %v, want %v", got, want)
			}
		}
		if a, b := store.membersOf(d.ID, "A"), store.membersOf(d.ID, "B"); len(a)+len(b) != 4 {
			t.Fatalf("stored member rows = %v and %v, want the 4 of the draw unchanged", a, b)
		}
	})

	t.Run("a non-member gets not_found (AC-T014)", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		store.seedDraw(match, testNow, []int64{userCreator, userAnna}, []int64{userBen, userCara})
		svc, _ := newService(store, testNow)

		if _, err := svc.Page(t.Context(), userOutsider, roomLive, match); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Page by a non-member error = %v, want ErrNotFound", err)
		}
	})

	t.Run("a failed draw read fails the page", func(t *testing.T) {
		t.Parallel()
		store, match := matchOfFive()
		store.seedDraw(match, testNow, []int64{userCreator, userAnna}, []int64{userBen, userCara})
		store.fault("Draw", errBoom)
		svc, _ := newService(store, testNow)

		if _, err := svc.Page(t.Context(), userAnna, roomLive, match); !errors.Is(err, errBoom) {
			t.Fatalf("Page error = %v, want the read failure", err)
		}
	})
}
