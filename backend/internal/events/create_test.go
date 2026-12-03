package events_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// futureTime is one hour after testNow, on a minute boundary.
var futureTime = testNow.Add(time.Hour)

// validCreate returns a create input that every rule accepts.
func validCreate() events.CreateInput {
	return events.CreateInput{Name: "Party", StartsAt: "2026-12-03T11:00:00Z", MaximumUsers: 5}
}

func TestCreate(t *testing.T) {
	t.Parallel()

	t.Run("an active member creates an event: the creator is the only participant, one seat used (REQ-E001, REQ-E003, REQ-E005, REQ-E006)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, log := newService(store, testNow)

		got, err := svc.Create(t.Context(), userCreator, roomLive, validCreate())
		if err != nil {
			t.Fatalf("Create: unexpected error: %v", err)
		}
		if got.Name != "Party" || !got.StartsAt.Equal(futureTime) || got.MaximumUsers != 5 || got.ParticipantCount != 1 || got.RoomID != roomLive {
			t.Fatalf("Create = %+v, want the event with one seat used", got)
		}
		rows := store.rowsOf(got.ID, userCreator)
		if len(rows) != 1 || rows[0].role != events.RoleCreator || rows[0].ended {
			t.Fatalf("participation rows of the creator = %+v, want one active creator row", rows)
		}
		requireActions(t, log, events.ActionCreate)
		if log.entries[0].EventID != got.ID || log.entries[0].RoomID != roomLive || log.entries[0].UserID != userCreator {
			t.Fatalf("log entry = %+v, want the user, the room and the event", log.entries[0])
		}
	})

	t.Run("the time is an RFC 3339 timestamp with an offset, stored in UTC (REQ-E010, REQ-E011)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)
		in := validCreate()
		in.StartsAt = "2026-12-03T12:00:00+01:00"

		got, err := svc.Create(t.Context(), userCreator, roomLive, in)
		if err != nil {
			t.Fatalf("Create with +01:00: unexpected error: %v", err)
		}
		if !got.StartsAt.Equal(futureTime) || got.StartsAt.Location() != time.UTC {
			t.Fatalf("StartsAt = %v, want %v in UTC", got.StartsAt, futureTime)
		}
	})

	t.Run("a time that is refused is validation_failed, and no event is created (REQ-E010, REQ-E014)", func(t *testing.T) {
		t.Parallel()
		cases := map[string]string{
			"missing":            "",
			"no offset":          "2026-12-03T11:00:00",
			"fractional seconds": "2026-12-03T11:00:00.000Z",
			"non-zero seconds":   "2026-12-03T11:00:15Z",
			"not a time":         "tomorrow at noon",
			"equal to now":       "2026-12-03T10:00:00Z",
			"before now":         "2026-12-03T09:59:00Z",
		}
		for name, startsAt := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				store := newFakeStore()
				svc, log := newService(store, testNow)
				in := validCreate()
				in.StartsAt = startsAt

				_, err := svc.Create(t.Context(), userCreator, roomLive, in)
				if !errors.Is(err, events.ErrValidation) {
					t.Fatalf("Create(%q) error = %v, want ErrValidation", startsAt, err)
				}
				if len(store.data.events) != 0 {
					t.Fatalf("events after a refused create = %d, want none", len(store.data.events))
				}
				requireActions(t, log)
			})
		}
	})

	t.Run("a maximum from 2 to 50 is accepted, and any other is validation_failed (REQ-E013)", func(t *testing.T) {
		t.Parallel()
		for _, maximum := range []int{2, 50} {
			store := newFakeStore()
			svc, _ := newService(store, testNow)
			in := validCreate()
			in.MaximumUsers = maximum
			if _, err := svc.Create(t.Context(), userCreator, roomLive, in); err != nil {
				t.Fatalf("Create with maximum %d: unexpected error: %v", maximum, err)
			}
		}
		for _, maximum := range []int{0, 1, 51} {
			store := newFakeStore()
			svc, _ := newService(store, testNow)
			in := validCreate()
			in.MaximumUsers = maximum
			_, err := svc.Create(t.Context(), userCreator, roomLive, in)
			if !errors.Is(err, events.ErrValidation) || len(store.data.events) != 0 {
				t.Fatalf("Create with maximum %d: error = %v, events = %d; want ErrValidation and no event", maximum, err, len(store.data.events))
			}
		}
	})

	t.Run("the name follows the room name rules: normalised when valid, refused otherwise (REQ-E008)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)

		in := validCreate()
		in.Name = "  Party  Night "
		got, err := svc.Create(t.Context(), userCreator, roomLive, in)
		if err != nil || got.Name != "Party Night" {
			t.Fatalf("Create with a spaced name = %q, %v; want %q stored", got.Name, err, "Party Night")
		}
		for name, bad := range map[string]string{
			"empty":         "   ",
			"51 characters": strings.Repeat("a", 51),
			"a tab":         "a\tb",
		} {
			in := validCreate()
			in.Name = bad
			if _, err := svc.Create(t.Context(), userCreator, roomLive, in); !errors.Is(err, events.ErrValidation) {
				t.Fatalf("Create with the %s name error = %v, want ErrValidation", name, err)
			}
		}
	})

	t.Run("two events in one room may have the same name (REQ-E009)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, _ := newService(store, testNow)
		for range 2 {
			if _, err := svc.Create(t.Context(), userCreator, roomLive, validCreate()); err != nil {
				t.Fatalf("Create: unexpected error: %v", err)
			}
		}
		if len(store.data.events) != 2 {
			t.Fatalf("events = %d, want 2", len(store.data.events))
		}
	})

	t.Run("a user who is not an active member is refused before the input is checked (REQ-E004, REQ-E076)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, log := newService(store, testNow)
		in := validCreate()
		in.MaximumUsers = 1

		_, err := svc.Create(t.Context(), userOutsider, roomLive, in)
		if !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("Create by a non-member error = %v, want ErrNotFound", err)
		}
		requireActions(t, log)
	})

	t.Run("a failed participation write leaves no event behind (REQ-E074)", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		store.fault("InsertParticipation", errBoom)
		svc, log := newService(store, testNow)

		_, err := svc.Create(t.Context(), userCreator, roomLive, validCreate())
		if !errors.Is(err, errBoom) {
			t.Fatalf("Create error = %v, want the write failure", err)
		}
		if len(store.data.events) != 0 {
			t.Fatalf("events after the failed create = %d, want none", len(store.data.events))
		}
		requireActions(t, log)
	})
}
