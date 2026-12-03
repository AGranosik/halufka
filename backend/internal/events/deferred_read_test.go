package events_test

import (
	"errors"
	"testing"

	"github.com/AGranosik/halufka/backend/internal/events"
)

// TestDeferredInputIsReadAfterTheChecks pins REQ-E076 for the reads of the input: the
// membership and creator checks run before the input is read, and a read error is returned
// unchanged.
func TestDeferredInputIsReadAfterTheChecks(t *testing.T) {
	t.Parallel()
	errBody := errors.New("test: body not readable")

	t.Run("a non-member's create does not read the input", func(t *testing.T) {
		t.Parallel()
		svc, _ := newService(newFakeStore(), testNow)
		read := false
		_, err := svc.CreateFrom(t.Context(), userOutsider, roomLive, func() (events.CreateInput, error) {
			read = true
			return validCreate(), nil
		})
		if !errors.Is(err, events.ErrNotFound) {
			t.Fatalf("CreateFrom by a non-member error = %v, want ErrNotFound", err)
		}
		if read {
			t.Fatal("CreateFrom by a non-member read the input, want the membership check first")
		}
	})

	t.Run("a member's create returns the read error unchanged and stores nothing", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		svc, log := newService(store, testNow)
		_, err := svc.CreateFrom(t.Context(), userCreator, roomLive, func() (events.CreateInput, error) {
			return events.CreateInput{}, errBody
		})
		if !errors.Is(err, errBody) {
			t.Fatalf("CreateFrom error = %v, want the read error", err)
		}
		requireActions(t, log)
	})

	t.Run("a non-creator's edit does not read the input", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, _ := newService(store, testNow)
		read := false
		_, err := svc.EditFrom(t.Context(), userAnna, roomLive, party, func() (events.EditInput, error) {
			read = true
			return events.EditInput{}, nil
		})
		if !errors.Is(err, events.ErrNotCreator) {
			t.Fatalf("EditFrom by a non-creator error = %v, want ErrNotCreator", err)
		}
		if read {
			t.Fatal("EditFrom by a non-creator read the input, want the creator check first")
		}
	})

	t.Run("a creator's edit returns the read error and changes nothing, and a read input is applied", func(t *testing.T) {
		t.Parallel()
		store := newFakeStore()
		party := store.seedEvent("Party", futureTime, 5, userCreator)
		svc, log := newService(store, testNow)
		if _, err := svc.EditFrom(t.Context(), userCreator, roomLive, party, func() (events.EditInput, error) {
			return events.EditInput{}, errBody
		}); !errors.Is(err, errBody) {
			t.Fatalf("EditFrom error = %v, want the read error", err)
		}
		if e, _ := store.event(party); e.name != "Party" {
			t.Fatalf("name after the refused edit = %q, want Party", e.name)
		}
		if _, err := svc.EditFrom(t.Context(), userCreator, roomLive, party, func() (events.EditInput, error) {
			return events.EditInput{Name: strPtr("Renamed")}, nil
		}); err != nil {
			t.Fatalf("EditFrom: unexpected error: %v", err)
		}
		if e, _ := store.event(party); e.name != "Renamed" {
			t.Fatalf("name after the edit = %q, want Renamed", e.name)
		}
		requireActions(t, log, events.ActionEdit)
	})
}
