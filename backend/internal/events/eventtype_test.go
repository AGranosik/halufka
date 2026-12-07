package events_test

import (
	"errors"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// football is the API value of the football match type (REQ-T014), as a request sends it.
const football = "football_match"

// validMatch returns a create input of a football match with the maximum and the team size.
func validMatch(maximum, teamSize int) events.CreateInput {
	in := validCreate()
	in.MaximumUsers = maximum
	in.Type = strPtr(football)
	in.TeamSize = intPtr(teamSize)
	return in
}

// sentTeamSize is the team size field of a change that carries n; sentNull carries null.
func sentTeamSize(n int) events.OptionalInt { return events.OptionalInt{Set: true, Value: intPtr(n)} }

var sentNull = events.OptionalInt{Set: true}

func TestCreateWithAType(t *testing.T) {
	t.Parallel()

	t.Run("a football match with maximum 4 and team size 4 is stored with both (AC-T001, REQ-T015)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, log := newService(store, testNow)

		got, err := svc.Create(t.Context(), userCreator, roomLive, validMatch(4, 4))
		if err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		if got.Type != events.TypeFootballMatch || got.TeamSize != 4 {
			t.Fatalf("Create = type %q, team size %d; want football_match and 4", got.Type, got.TeamSize)
		}
		e, _ := store.event(got.ID)
		if e.eventType != events.TypeFootballMatch || e.teamSize != 4 {
			t.Fatalf("stored type %q, team size %d; want football_match and 4", e.eventType, e.teamSize)
		}
		requireActions(t, log, events.ActionCreate)
	})

	t.Run("an event with no type field, or with type null, has no type and no team size (AC-T002, REQ-T010, REQ-T017)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)
		withNull := validCreate()
		withNull.Type, withNull.TeamSize = nil, nil

		for _, in := range []events.CreateInput{validCreate(), withNull} {
			got, err := svc.Create(t.Context(), userCreator, roomLive, in)
			if err != nil {
				t.Fatalf("Create: unexpected error: %v", err)
			}
			if got.Type != events.TypeNone || got.TeamSize != 0 {
				t.Fatalf("Create = type %q, team size %d; want no type and no team size", got.Type, got.TeamSize)
			}
		}
	})

	t.Run("the team sizes 2, 10 and 50 are accepted with maximum 50 (AC-T029, REQ-T016)", func(t *testing.T) {
		t.Parallel()
		for _, size := range []int{2, 10, 50} {
			store := newFakeStore()
			svc, _ := newService(store, testNow)
			got, err := svc.Create(t.Context(), userCreator, roomLive, validMatch(50, size))
			if err != nil || got.TeamSize != size {
				t.Fatalf("Create with team size %d = %d, %v; want it stored", size, got.TeamSize, err)
			}
		}
	})

	t.Run("a team size equal to the maximum is accepted (REQ-T018)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)
		if _, err := svc.Create(t.Context(), userCreator, roomLive, validMatch(2, 2)); err != nil {
			t.Fatalf("Create with team size 2 and maximum 2: unexpected error: %v", err)
		}
	})

	refused := []struct {
		name string
		in   func() events.CreateInput
	}{
		{"an unknown type (AC-T003, REQ-T050)", func() events.CreateInput {
			in := validCreate()
			in.Type = strPtr("basketball")
			return in
		}},
		{"an empty type (REQ-T050)", func() events.CreateInput {
			in := validMatch(4, 4)
			in.Type = strPtr("")
			return in
		}},
		{"a football match without a team size (AC-T028, REQ-T015)", func() events.CreateInput {
			in := validMatch(4, 4)
			in.TeamSize = nil
			return in
		}},
		{"team size -2 (AC-T029, REQ-T016)", func() events.CreateInput { return validMatch(50, -2) }},
		{"team size 0 (AC-T029)", func() events.CreateInput { return validMatch(50, 0) }},
		{"team size 3, odd (AC-T029)", func() events.CreateInput { return validMatch(50, 3) }},
		{"team size 52, above 50 (AC-T029)", func() events.CreateInput { return validMatch(50, 52) }},
		{"team size 6 above maximum 4 (AC-T032, REQ-T018)", func() events.CreateInput { return validMatch(4, 6) }},
		{"team size 4 on an event with no type (AC-T031, REQ-T017)", func() events.CreateInput {
			in := validCreate()
			in.TeamSize = intPtr(4)
			return in
		}},
		{"a football match with an invalid maximum (REQ-E013)", func() events.CreateInput { return validMatch(1, 2) }},
	}
	for _, tt := range refused {
		t.Run(tt.name+" is validation_failed, and no event is created", func(t *testing.T) {
			t.Parallel()
			store := newFakeStore()
			svc, log := newService(store, testNow)

			_, err := svc.Create(t.Context(), userCreator, roomLive, tt.in())
			if !errors.Is(err, events.ErrValidation) {
				t.Fatalf("Create error = %v, want ErrValidation", err)
			}
			if len(store.data.events) != 0 {
				t.Fatalf("events after a refused create = %d, want none", len(store.data.events))
			}
			requireActions(t, log)
		})
	}

	t.Run("a non-member with an unknown type gets not_found, before the input is checked (REQ-E076)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)
		in := validCreate()
		in.Type = strPtr("basketball")

		if _, err := svc.Create(t.Context(), userOutsider, roomLive, in); !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Create by a non-member error = %v, want ErrNotFound", err)
		}
	})
}

func TestEditTeamSize(t *testing.T) {
	t.Parallel()

	// matchWith returns a store with a football match of maximum 6 and team size 4, with the
	// creator and the given members as participants.
	matchWith := func(members ...int64) (*fakeStore, int64) {
		store := newFakeStore()
		match := store.seedMatch("Match", futureTime, 6, 4, userCreator)
		for _, u := range members {
			store.seedJoin(match, u, testNow)
		}
		return store, match
	}

	accepted := []struct {
		name         string
		members      []int64
		in           events.EditInput
		wantMaximum  int
		wantTeamSize int
	}{
		{"the maximum lowered to the team size, 4 (AC-T032)", []int64{userAnna}, events.EditInput{MaximumUsers: intPtr(4)}, 4, 4},
		{"the maximum to 3 and the team size to 2 in one request (AC-T032, REQ-T018 (1))", []int64{userAnna},
			events.EditInput{MaximumUsers: intPtr(3), TeamSize: sentTeamSize(2)}, 3, 2},
		{"the team size to 2 (AC-T033, REQ-T019)", nil, events.EditInput{TeamSize: sentTeamSize(2)}, 6, 2},
		{"the team size to 6, equal to the maximum (REQ-T018)", nil, events.EditInput{TeamSize: sentTeamSize(6)}, 6, 6},
		{"a new name only keeps the team size (AC-T033, REQ-T019 (1))", nil, events.EditInput{Name: strPtr("Renamed")}, 6, 4},
	}
	for _, tt := range accepted {
		t.Run(tt.name+" is saved, with one edit line", func(t *testing.T) {
			t.Parallel()
			store, match := matchWith(tt.members...)
			svc, log := newService(store, testNow)

			got, err := svc.Edit(t.Context(), userCreator, roomLive, match, tt.in)
			if err != nil {
				t.Fatalf("Edit: unexpected error: %v", err)
			}
			if got.MaximumUsers != tt.wantMaximum || got.TeamSize != tt.wantTeamSize || got.Type != events.TypeFootballMatch {
				t.Fatalf("Edit = maximum %d, team size %d, type %q; want %d, %d, football_match", got.MaximumUsers, got.TeamSize, got.Type, tt.wantMaximum, tt.wantTeamSize)
			}
			e, _ := store.event(match)
			if e.maximum != tt.wantMaximum || e.teamSize != tt.wantTeamSize {
				t.Fatalf("stored maximum %d, team size %d; want %d and %d", e.maximum, e.teamSize, tt.wantMaximum, tt.wantTeamSize)
			}
			requireActions(t, log, events.ActionEdit)
		})
	}

	refused := []struct {
		name    string
		members []int64
		in      events.EditInput
		want    error
	}{
		{"the maximum to 3, below the team size 4 (AC-T032)", []int64{userAnna}, events.EditInput{MaximumUsers: intPtr(3)}, events.ErrValidation},
		{"the team size to 8, above the maximum 6 (AC-T032)", nil, events.EditInput{TeamSize: sentTeamSize(8)}, events.ErrValidation},
		{"the team size null (AC-T033, REQ-T019 (1))", nil, events.EditInput{TeamSize: sentNull}, events.ErrValidation},
		{"the team size 3, odd (REQ-T016)", nil, events.EditInput{TeamSize: sentTeamSize(3)}, events.ErrValidation},
		{"the team size 0 (REQ-T016)", nil, events.EditInput{TeamSize: sentTeamSize(0)}, events.ErrValidation},
		{"the team size -2 (REQ-T016)", nil, events.EditInput{TeamSize: sentTeamSize(-2)}, events.ErrValidation},
		{"the maximum to 3 with 5 participants: the team size rule comes first (AC-T032, REQ-T018 (2))",
			[]int64{userAnna, userBen, userCara, userDan}, events.EditInput{MaximumUsers: intPtr(3)}, events.ErrValidation},
		{"the maximum to 4 with 5 participants is max_below_participants (AC-T032, REQ-E035)",
			[]int64{userAnna, userBen, userCara, userDan}, events.EditInput{MaximumUsers: intPtr(4)}, events.ErrMaxBelowParticipants},
	}
	for _, tt := range refused {
		t.Run(tt.name+" is refused, and nothing changes", func(t *testing.T) {
			t.Parallel()
			store, match := matchWith(tt.members...)
			svc, log := newService(store, testNow)

			_, err := svc.Edit(t.Context(), userCreator, roomLive, match, tt.in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Edit error = %v, want %v", err, tt.want)
			}
			if e, _ := store.event(match); e.maximum != 6 || e.teamSize != 4 {
				t.Fatalf("stored maximum %d, team size %d after the refusal; want 6 and 4", e.maximum, e.teamSize)
			}
			requireActions(t, log)
		})
	}

	t.Run("a member who is not the creator gets not_creator, even with an invalid team size (AC-T033, REQ-E076)", func(t *testing.T) {
		t.Parallel()
		store, match := matchWith(userAnna)
		svc, _ := newService(store, testNow)

		if _, err := svc.Edit(t.Context(), userAnna, roomLive, match, events.EditInput{TeamSize: sentTeamSize(3)}); !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("Edit by a member error = %v, want ErrNotCreator", err)
		}
	})

	t.Run("the team size can be changed after the event time (AC-T033, REQ-T019 (3))", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		match := store.seedMatch("Match", pastTime, 6, 4, userCreator)
		svc, _ := newService(store, testNow)

		got, err := svc.Edit(t.Context(), userCreator, roomLive, match, events.EditInput{TeamSize: sentTeamSize(2)})
		if err != nil || got.TeamSize != 2 {
			t.Fatalf("Edit after the time = %d, %v; want team size 2", got.TeamSize, err)
		}
	})

	t.Run("an event with no type refuses a team size, and takes null or no team size (AC-T031, REQ-T017)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, log := newService(store, testNow)

		if _, err := svc.Edit(t.Context(), userCreator, roomLive, party, events.EditInput{TeamSize: sentTeamSize(4)}); !errors.Is(err, events.ErrValidation) {
			t.Fatalf("Edit with team size 4 error = %v, want ErrValidation", err)
		}
		for _, in := range []events.EditInput{{TeamSize: sentNull}, {Name: strPtr("Renamed")}} {
			got, err := svc.Edit(t.Context(), userCreator, roomLive, party, in)
			if err != nil || got.Type != events.TypeNone || got.TeamSize != 0 {
				t.Fatalf("Edit %+v = type %q, team size %d, %v; want no type and no team size", in, got.Type, got.TeamSize, err)
			}
		}
		if e, _ := store.event(party); e.teamSize != 0 || e.eventType != events.TypeNone {
			t.Fatalf("stored type %q, team size %d; want none", e.eventType, e.teamSize)
		}
		requireActions(t, log, events.ActionEdit, events.ActionEdit)
	})
}

func TestListAndPageCarryTheTypeAndTheTeamSize(t *testing.T) {
	t.Parallel()
	store := newFakeStore()
	party := store.seedEvent("Party", futureTime, 5, userCreator)
	match := store.seedMatch("Match", futureTime.Add(1), 6, 4, userCreator)
	svc, _ := newService(store, testNow)

	list, err := svc.List(t.Context(), userAnna, roomLive)
	if err != nil || len(list) != 2 {
		t.Fatalf("List = %+v, %v; want two events", list, err)
	}
	if list[0].ID != party || list[0].Type != events.TypeNone || list[0].TeamSize != 0 {
		t.Fatalf("first item = %+v, want the event with no type", list[0])
	}
	if list[1].ID != match || list[1].Type != events.TypeFootballMatch || list[1].TeamSize != 4 {
		t.Fatalf("second item = %+v, want the football match with team size 4", list[1])
	}
	page, err := svc.Page(t.Context(), userAnna, roomLive, match)
	if err != nil || page.Event.Type != events.TypeFootballMatch || page.Event.TeamSize != 4 {
		t.Fatalf("Page = %+v, %v; want the football match with team size 4", page.Event, err)
	}
}

// TestFootballMatchFollowsTheEventRules covers AC-T022 (REQ-T013): the join, leave, removal, edit
// and delete cases give the same results on a football match with team size 2 as on an event with
// no type.
func TestFootballMatchFollowsTheEventRules(t *testing.T) {
	t.Parallel()
	type step struct {
		name string
		run  func(svc *events.Service, eventID int64) error
	}
	steps := func(t *testing.T) []step {
		t.Helper()
		return []step{
			{"Anna joins", func(svc *events.Service, id int64) error {
				_, err := svc.Join(t.Context(), userAnna, roomLive, id)
				return err
			}},
			{"Ben joins a full event", func(svc *events.Service, id int64) error {
				_, err := svc.Join(t.Context(), userBen, roomLive, id)
				return err
			}},
			{"the creator renames it and moves it", func(svc *events.Service, id int64) error {
				_, err := svc.Edit(t.Context(), userCreator, roomLive, id, events.EditInput{Name: strPtr("Renamed"), StartsAt: strPtr("2026-12-03T13:00:00Z")})
				return err
			}},
			{"the creator sets the maximum to 3", func(svc *events.Service, id int64) error {
				_, err := svc.Edit(t.Context(), userCreator, roomLive, id, events.EditInput{MaximumUsers: intPtr(3)})
				return err
			}},
			{"Ben joins", func(svc *events.Service, id int64) error {
				_, err := svc.Join(t.Context(), userBen, roomLive, id)
				return err
			}},
			{"the creator sets the maximum to 2, below the seats", func(svc *events.Service, id int64) error {
				_, err := svc.Edit(t.Context(), userCreator, roomLive, id, events.EditInput{MaximumUsers: intPtr(2)})
				return err
			}},
			{"Anna leaves", func(svc *events.Service, id int64) error {
				return svc.Leave(t.Context(), userAnna, roomLive, id)
			}},
			{"the creator removes Ben", func(svc *events.Service, id int64) error {
				return svc.Remove(t.Context(), userCreator, roomLive, id, userBen)
			}},
			{"Ben joins again after the removal", func(svc *events.Service, id int64) error {
				_, err := svc.Join(t.Context(), userBen, roomLive, id)
				return err
			}},
			{"the creator sets the maximum to 2", func(svc *events.Service, id int64) error {
				_, err := svc.Edit(t.Context(), userCreator, roomLive, id, events.EditInput{MaximumUsers: intPtr(2)})
				return err
			}},
			{"the creator leaves", func(svc *events.Service, id int64) error {
				return svc.Leave(t.Context(), userCreator, roomLive, id)
			}},
			{"Anna deletes it", func(svc *events.Service, id int64) error {
				return svc.Delete(t.Context(), userAnna, roomLive, id)
			}},
			{"the creator deletes it", func(svc *events.Service, id int64) error {
				return svc.Delete(t.Context(), userCreator, roomLive, id)
			}},
			{"Cara joins the deleted event", func(svc *events.Service, id int64) error {
				_, err := svc.Join(t.Context(), userCara, roomLive, id)
				return err
			}},
		}
	}

	plainStore := newFakeStore()
	plain := plainStore.seedEvent("Party", futureTime, 2, userCreator)
	plainSvc, _ := newService(plainStore, testNow)
	matchStore := newFakeStore()
	match := matchStore.seedMatch("Party", futureTime, 2, 2, userCreator)
	matchSvc, _ := newService(matchStore, testNow)

	for _, s := range steps(t) {
		want := s.run(plainSvc, plain)
		got := s.run(matchSvc, match)
		if !sameOutcome(got, want) {
			t.Fatalf("%s: football match error = %v, event with no type error = %v; want the same result", s.name, got, want)
		}
	}
}

// sameOutcome reports whether two action results are the same refusal, or both a success.
func sameOutcome(a, b error) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	for _, sentinel := range []error{
		events.ErrNotFound, events.ErrNotCreator, events.ErrCreatorCannotLeave, events.ErrCannotRemoveCreator,
		events.ErrEventFull, events.ErrEventPassed, events.ErrMaxBelowParticipants, events.ErrValidation,
	} {
		if errors.Is(a, sentinel) {
			return errors.Is(b, sentinel)
		}
	}
	return false
}
